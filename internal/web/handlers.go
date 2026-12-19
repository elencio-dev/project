package web

import (
	"errors"
	"net/http"
	"net/mail"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"

	"github.com/elencio-dev/project/internal/latepay"
	"github.com/elencio-dev/project/internal/letters"
	"github.com/elencio-dev/project/internal/store"
)

func hashPassword(pw string, cost int) ([]byte, error) {
	return bcrypt.GenerateFromPassword([]byte(pw), cost)
}

// ---------- páginas públicas ----------

func (s *Server) home(w http.ResponseWriter, r *http.Request) {
	if s.session(r) != nil {
		http.Redirect(w, r, "/invoices", http.StatusSeeOther)
		return
	}
	s.render(w, "home.html", http.StatusOK, page{Title: "Devido — cobre o que lhe devem", Data: s.rateInfo()})
}

type rateData struct{ Annual, Reference string }

func (s *Server) rateInfo() rateData {
	p := latepay.NewParams(s.cfg.ReferenceRateBP)
	return rateData{Annual: FormatPercentBP(p.AnnualRateBP()), Reference: FormatPercentBP(p.ReferenceRateBP)}
}

func (s *Server) registerForm(w http.ResponseWriter, r *http.Request) {
	if !s.cfg.AllowRegistration {
		http.NotFound(w, r)
		return
	}
	s.render(w, "register.html", http.StatusOK, page{Title: "Criar conta"})
}

func validEmail(e string) (string, bool) {
	e = strings.TrimSpace(e)
	if len(e) == 0 || len(e) > 254 {
		return "", false
	}
	a, err := mail.ParseAddress(e)
	if err != nil || a.Address != e {
		return "", false
	}
	return strings.ToLower(e), true
}

func (s *Server) registerSubmit(w http.ResponseWriter, r *http.Request) {
	if !s.cfg.AllowRegistration {
		http.NotFound(w, r)
		return
	}
	if !s.limiter.allow("reg:"+clientIP(r), s.cfg.Now()) {
		http.Error(w, "demasiadas tentativas; tente mais tarde", http.StatusTooManyRequests)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "pedido inválido", http.StatusBadRequest)
		return
	}
	name := strings.TrimSpace(r.PostFormValue("name"))
	email, okEmail := validEmail(r.PostFormValue("email"))
	pw := r.PostFormValue("password")
	fail := func(msg string) {
		s.render(w, "register.html", http.StatusUnprocessableEntity, page{Title: "Criar conta", Error: msg})
	}
	switch {
	case name == "" || utf8.RuneCountInString(name) > 80:
		fail("Indique o seu nome (até 80 caracteres).")
		return
	case !okEmail:
		fail("E-mail inválido.")
		return
	case len(pw) < 10 || len(pw) > 72:
		fail("A palavra-passe deve ter entre 10 e 72 caracteres.")
		return
	}
	hash, err := hashPassword(pw, s.cfg.BcryptCost)
	if err != nil {
		s.serverError(w, err)
		return
	}
	id, err := s.st.CreateUser(r.Context(), email, name, string(hash))
	if errors.Is(err, store.ErrEmailUsed) {
		fail("Não foi possível criar a conta com estes dados.") // mensagem genérica: não revela contas existentes
		return
	}
	if err != nil {
		s.serverError(w, err)
		return
	}
	s.startSession(w, r, id)
}

func (s *Server) startSession(w http.ResponseWriter, r *http.Request, userID int64) {
	tok, err := s.st.CreateSession(r.Context(), userID, s.cfg.SessionTTL)
	if err != nil {
		s.serverError(w, err)
		return
	}
	s.setSessionCookie(w, tok, int(s.cfg.SessionTTL.Seconds()))
	http.Redirect(w, r, "/invoices", http.StatusSeeOther)
}

func (s *Server) loginForm(w http.ResponseWriter, r *http.Request) {
	s.render(w, "login.html", http.StatusOK, page{Title: "Entrar", Data: s.cfg.AllowRegistration})
}

func (s *Server) loginSubmit(w http.ResponseWriter, r *http.Request) {
	if !s.limiter.allow("login:"+clientIP(r), s.cfg.Now()) {
		http.Error(w, "demasiadas tentativas; tente mais tarde", http.StatusTooManyRequests)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "pedido inválido", http.StatusBadRequest)
		return
	}
	pw := []byte(r.PostFormValue("password"))
	u, err := s.st.UserByEmail(r.Context(), r.PostFormValue("email"))
	hash := s.dummy
	if err == nil {
		hash = []byte(u.PasswordHash)
	}
	okPw := bcrypt.CompareHashAndPassword(hash, pw) == nil
	if err != nil || !okPw {
		s.render(w, "login.html", http.StatusUnauthorized, page{Title: "Entrar", Error: "E-mail ou palavra-passe incorretos.", Data: s.cfg.AllowRegistration})
		return
	}
	s.startSession(w, r, u.ID)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request, _ *store.Session) {
	if c, err := r.Cookie(cookieName); err == nil {
		_ = s.st.DeleteSession(r.Context(), c.Value)
	}
	s.setSessionCookie(w, "", -1)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// ---------- faturas ----------

type invoiceView struct {
	ID                              int64
	Number, Client, Amount, DueDate string
	Status, StatusClass, Stage      string
	Days                            int
	Interest, Compensation, Total   string
	Paid                            bool
}

type dashboard struct {
	Rows                                           []invoiceView
	Outstanding, Interest, Compensation, Claimable string
	OverdueCount                                   int
	Rate                                           rateData
}

var stageLabel = map[latepay.Stage]string{
	latepay.StageNotDue:   "—",
	latepay.StageFriendly: "Lembrete cordial",
	latepay.StageFirm:     "Aviso firme",
	latepay.StageFormal:   "Interpelação formal",
}

func today(now time.Time) time.Time {
	y, m, d := now.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func (s *Server) dashboard(w http.ResponseWriter, r *http.Request, sess *store.Session) {
	invs, err := s.st.ListInvoices(r.Context(), sess.User.ID)
	if err != nil {
		s.serverError(w, err)
		return
	}
	params := latepay.NewParams(s.cfg.ReferenceRateBP)
	asOf := today(s.cfg.Now())
	var d dashboard
	var out, intr, comp int64
	for _, inv := range invs {
		v := invoiceView{ID: inv.ID, Number: inv.Number, Client: inv.Client, Amount: FormatMoney(inv.AmountCents),
			DueDate: inv.DueDate.Format("2006-01-02"), Paid: inv.PaidAt != nil}
		if v.Paid {
			v.Status, v.StatusClass = "Paga", "ok"
			d.Rows = append(d.Rows, v)
			continue
		}
		res, err := params.Calculate(inv.AmountCents, inv.DueDate, asOf)
		if err != nil {
			s.serverError(w, err)
			return
		}
		v.Days = res.DaysOverdue
		v.Interest, v.Compensation, v.Total = FormatMoney(res.InterestCents), FormatMoney(res.CompensationCents), FormatMoney(res.TotalCents)
		v.Stage = stageLabel[latepay.StageFor(res.DaysOverdue)]
		switch {
		case res.DaysOverdue > 0:
			v.Status, v.StatusClass = "Em atraso há "+strconv.Itoa(res.DaysOverdue)+" dia(s)", "late"
			d.OverdueCount++
			intr += res.InterestCents
			comp += res.CompensationCents
		case inv.DueDate.Sub(asOf) <= 7*24*time.Hour:
			v.Status, v.StatusClass = "Vence em breve", "soon"
		default:
			v.Status, v.StatusClass = "No prazo", "ok"
		}
		out += inv.AmountCents
		d.Rows = append(d.Rows, v)
	}
	d.Outstanding, d.Interest, d.Compensation = FormatMoney(out), FormatMoney(intr), FormatMoney(comp)
	d.Claimable = FormatMoney(out + intr + comp)
	d.Rate = s.rateInfo()
	s.render(w, "invoices.html", http.StatusOK, page{Title: "Faturas", User: &sess.User, CSRF: sess.CSRF, Data: d})
}

type invoiceFormData struct {
	Number, Client, Amount, Issue, Due string
}

func (s *Server) invoiceForm(w http.ResponseWriter, r *http.Request, sess *store.Session) {
	issue := today(s.cfg.Now())
	s.render(w, "invoice_new.html", http.StatusOK, page{Title: "Nova fatura", User: &sess.User, CSRF: sess.CSRF,
		Data: invoiceFormData{Issue: issue.Format("2006-01-02"), Due: latepay.DefaultDue(issue).Format("2006-01-02")}})
}

func (s *Server) invoiceCreate(w http.ResponseWriter, r *http.Request, sess *store.Session) {
	f := invoiceFormData{
		Number: strings.TrimSpace(r.PostFormValue("number")), Client: strings.TrimSpace(r.PostFormValue("client")),
		Amount: strings.TrimSpace(r.PostFormValue("amount")), Issue: r.PostFormValue("issue"), Due: r.PostFormValue("due"),
	}
	fail := func(msg string) {
		s.render(w, "invoice_new.html", http.StatusUnprocessableEntity, page{Title: "Nova fatura", User: &sess.User, CSRF: sess.CSRF, Error: msg, Data: f})
	}
	if f.Number == "" || utf8.RuneCountInString(f.Number) > 40 {
		fail("Indique o número da fatura (até 40 caracteres).")
		return
	}
	if f.Client == "" || utf8.RuneCountInString(f.Client) > 120 {
		fail("Indique o cliente (até 120 caracteres).")
		return
	}
	cents, err := ParseMoney(f.Amount)
	if err != nil {
		fail("Valor inválido. Exemplo: 1234,56")
		return
	}
	issue, err1 := time.Parse("2006-01-02", f.Issue)
	due, err2 := time.Parse("2006-01-02", f.Due)
	if err1 != nil || err2 != nil {
		fail("Datas inválidas.")
		return
	}
	if due.Before(issue) {
		fail("O vencimento não pode ser anterior à emissão.")
		return
	}
	if _, err := s.st.CreateInvoice(r.Context(), store.Invoice{UserID: sess.User.ID, Number: f.Number, Client: f.Client,
		AmountCents: cents, IssueDate: issue, DueDate: due}); err != nil {
		s.serverError(w, err)
		return
	}
	http.Redirect(w, r, "/invoices", http.StatusSeeOther)
}

func invoiceID(r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return id, err == nil && id > 0
}

func (s *Server) invoicePaid(w http.ResponseWriter, r *http.Request, sess *store.Session) {
	id, ok := invoiceID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	switch err := s.st.MarkPaid(r.Context(), sess.User.ID, id, today(s.cfg.Now())); {
	case errors.Is(err, store.ErrNotFound):
		http.NotFound(w, r)
	case err != nil:
		s.serverError(w, err)
	default:
		http.Redirect(w, r, "/invoices", http.StatusSeeOther)
	}
}

func (s *Server) invoiceDelete(w http.ResponseWriter, r *http.Request, sess *store.Session) {
	id, ok := invoiceID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	switch err := s.st.DeleteInvoice(r.Context(), sess.User.ID, id); {
	case errors.Is(err, store.ErrNotFound):
		http.NotFound(w, r)
	case err != nil:
		s.serverError(w, err)
	default:
		http.Redirect(w, r, "/invoices", http.StatusSeeOther)
	}
}

type letterData struct {
	Invoice string
	Lang    string
	Text    string
	Stage   string
}

func (s *Server) letter(w http.ResponseWriter, r *http.Request, sess *store.Session) {
	id, ok := invoiceID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	inv, err := s.st.GetInvoice(r.Context(), sess.User.ID, id)
	if errors.Is(err, store.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		s.serverError(w, err)
		return
	}
	params := latepay.NewParams(s.cfg.ReferenceRateBP)
	res, err := params.Calculate(inv.AmountCents, inv.DueDate, today(s.cfg.Now()))
	if err != nil {
		s.serverError(w, err)
		return
	}
	stage := latepay.StageFor(res.DaysOverdue)
	lang := letters.ParseLang(r.URL.Query().Get("lang"))
	text, err := letters.Render(lang, letters.Data{
		SenderName: sess.User.Name, ClientName: inv.Client, InvoiceNumber: inv.Number,
		DueDate: inv.DueDate.Format("2006-01-02"), DaysOverdue: res.DaysOverdue,
		Principal: FormatMoney(inv.AmountCents), Interest: FormatMoney(res.InterestCents),
		Compensation: FormatMoney(res.CompensationCents), Total: FormatMoney(res.TotalCents),
		AnnualRate: FormatPercentBP(params.AnnualRateBP()), Stage: stage,
	})
	if err != nil {
		s.serverError(w, err)
		return
	}
	s.render(w, "letter.html", http.StatusOK, page{Title: "Carta de cobrança", User: &sess.User, CSRF: sess.CSRF,
		Data: letterData{Invoice: inv.Number, Lang: string(lang), Text: text, Stage: stageLabel[stage]}})
}
