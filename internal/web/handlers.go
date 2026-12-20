package web

import (
	"errors"
	"net/http"
	"net/mail"
	"net/url"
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
	s.render(w, "home.html", http.StatusOK, page{Title: "Devido — cobre o que te devem", Active: "home"})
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
	if !s.limiter.allow("reg:"+s.clientIP(r), s.cfg.Now()) {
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
		fail("A senha deve ter entre 10 e 72 caracteres.")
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
	s.render(w, "login.html", http.StatusOK, page{Title: "Entrar", Active: "login", Data: s.cfg.AllowRegistration})
}

func (s *Server) loginSubmit(w http.ResponseWriter, r *http.Request) {
	if !s.limiter.allow("login:"+s.clientIP(r), s.cfg.Now()) {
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
		s.render(w, "login.html", http.StatusUnauthorized, page{Title: "Entrar", Error: "E-mail ou senha incorretos.", Data: s.cfg.AllowRegistration})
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
	Kind, Status, Stage             string // Kind: late | soon | ok | paid
	Days                            int
	Multa, Juros, Total             string
	Paid                            bool
}

type counts struct{ All, Late, Open, Paid int }

type dashboard struct {
	Rows                                 []invoiceView
	Filter                               string
	Counts                               counts
	Outstanding, Multa, Juros, Claimable string
	Encargos                             string
	OverdueCount                         int
	Empty                                bool
}

var stageLabel = map[latepay.Stage]string{
	latepay.StageNotDue:   "—",
	latepay.StageFriendly: "Lembrete cordial",
	latepay.StageFirm:     "Aviso firme",
	latepay.StageFormal:   "Notificação formal",
}

var flashText = map[string]string{
	"created": "Fatura salva.",
	"paid":    "Fatura marcada como paga. Boa!",
	"deleted": "Fatura excluída.",
	"demo":    "Adicionamos 3 faturas de exemplo para você ver como funciona. Pode excluí-las quando quiser.",
}

// invoiceParams devolve a multa e os juros do contrato de uma fatura.
func invoiceParams(inv store.Invoice) latepay.Params {
	return latepay.Params{MultaBP: inv.MultaBP, JurosMensaisBP: inv.JurosBP}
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
	filter := r.URL.Query().Get("f")
	if filter != "late" && filter != "open" && filter != "paid" {
		filter = ""
	}
	asOf := today(s.cfg.Now())
	d := dashboard{Filter: filter, Empty: len(invs) == 0}
	var out, multa, juros int64
	for _, inv := range invs {
		v := invoiceView{ID: inv.ID, Number: inv.Number, Client: inv.Client, Amount: FormatMoney(inv.AmountCents),
			DueDate: inv.DueDate.Format("02/01/2006"), Paid: inv.PaidAt != nil}
		d.Counts.All++
		if v.Paid {
			v.Kind, v.Status = "paid", "Paga"
			d.Counts.Paid++
		} else {
			res, err := invoiceParams(inv).Calculate(inv.AmountCents, inv.DueDate, asOf)
			if err != nil {
				s.serverError(w, err)
				return
			}
			v.Days = res.DaysOverdue
			v.Multa, v.Juros, v.Total = FormatMoney(res.MultaCents), FormatMoney(res.JurosCents), FormatMoney(res.TotalCents)
			v.Stage = stageLabel[latepay.StageFor(res.DaysOverdue)]
			switch {
			case res.DaysOverdue > 0:
				v.Kind, v.Status = "late", "Atraso de "+strconv.Itoa(res.DaysOverdue)+" dia(s)"
				d.Counts.Late++
				d.OverdueCount++
				multa += res.MultaCents
				juros += res.JurosCents
			case inv.DueDate.Sub(asOf) <= 7*24*time.Hour:
				v.Kind, v.Status = "soon", "Vence em breve"
				d.Counts.Open++
			default:
				v.Kind, v.Status = "ok", "No prazo"
				d.Counts.Open++
			}
			out += inv.AmountCents
		}
		switch filter {
		case "late":
			if v.Kind != "late" {
				continue
			}
		case "open":
			if v.Kind != "soon" && v.Kind != "ok" {
				continue
			}
		case "paid":
			if v.Kind != "paid" {
				continue
			}
		}
		d.Rows = append(d.Rows, v)
	}
	d.Outstanding, d.Multa, d.Juros = FormatMoney(out), FormatMoney(multa), FormatMoney(juros)
	d.Claimable = FormatMoney(out + multa + juros)
	d.Encargos = FormatMoney(multa + juros)
	s.render(w, "invoices.html", http.StatusOK, page{Title: "Faturas", Active: "invoices", User: &sess.User, CSRF: sess.CSRF,
		Flash: flashText[r.URL.Query().Get("m")], Data: d})
}

// invoiceDemo cria 3 faturas de exemplo, só para quem ainda não tem nenhuma.
func (s *Server) invoiceDemo(w http.ResponseWriter, r *http.Request, sess *store.Session) {
	existing, err := s.st.ListInvoices(r.Context(), sess.User.ID)
	if err != nil {
		s.serverError(w, err)
		return
	}
	if len(existing) == 0 {
		t := today(s.cfg.Now())
		demo := []struct {
			num, client string
			cents       int64
			dueIn       int
		}{
			{"EXEMPLO-001", "Estúdio Aurora Ltda", 125000, -45},
			{"EXEMPLO-002", "Padaria Central", 48000, -5},
			{"EXEMPLO-003", "Studio Lume", 200000, 12},
		}
		for _, x := range demo {
			due := t.AddDate(0, 0, x.dueIn)
			if _, err := s.st.CreateInvoice(r.Context(), store.Invoice{UserID: sess.User.ID, Number: x.num, Client: x.client,
				AmountCents: x.cents, MultaBP: latepay.DefaultMultaBP, JurosBP: latepay.DefaultJurosMensaisBP,
				IssueDate: due.AddDate(0, 0, -30), DueDate: due}); err != nil {
				s.serverError(w, err)
				return
			}
		}
	}
	http.Redirect(w, r, "/invoices?m=demo", http.StatusSeeOther)
}

type invoiceFormData struct {
	Number, Client, Amount, Issue, Due string
	Multa, Juros                       string // porcentagens digitadas (ex.: "2", "1")
}

func (s *Server) invoiceForm(w http.ResponseWriter, r *http.Request, sess *store.Session) {
	issue := today(s.cfg.Now())
	s.render(w, "invoice_new.html", http.StatusOK, page{Title: "Nova fatura", Active: "new", User: &sess.User, CSRF: sess.CSRF,
		Data: invoiceFormData{Issue: issue.Format("2006-01-02"), Due: latepay.DefaultDue(issue).Format("2006-01-02"),
			Multa: strings.TrimSuffix(FormatPercentBP(latepay.DefaultMultaBP), "%"), Juros: strings.TrimSuffix(FormatPercentBP(latepay.DefaultJurosMensaisBP), "%")}})
}

func (s *Server) invoiceCreate(w http.ResponseWriter, r *http.Request, sess *store.Session) {
	f := invoiceFormData{
		Number: strings.TrimSpace(r.PostFormValue("number")), Client: strings.TrimSpace(r.PostFormValue("client")),
		Amount: strings.TrimSpace(r.PostFormValue("amount")), Issue: r.PostFormValue("issue"), Due: r.PostFormValue("due"),
		Multa: strings.TrimSpace(r.PostFormValue("multa")), Juros: strings.TrimSpace(r.PostFormValue("juros")),
	}
	fail := func(msg string) {
		s.render(w, "invoice_new.html", http.StatusUnprocessableEntity, page{Title: "Nova fatura", Active: "new", User: &sess.User, CSRF: sess.CSRF, Error: msg, Data: f})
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
		fail("Valor inválido. Exemplo: 1.234,56")
		return
	}
	multaBP, err1 := ParsePercentBP(f.Multa)
	jurosBP, err2 := ParsePercentBP(f.Juros)
	if err1 != nil || err2 != nil {
		fail("Multa e juros devem ser porcentagens entre 0 e 100. Exemplo: 2 e 1.")
		return
	}
	issue, errI := time.Parse("2006-01-02", f.Issue)
	due, errD := time.Parse("2006-01-02", f.Due)
	if errI != nil || errD != nil {
		fail("Datas inválidas.")
		return
	}
	if due.Before(issue) {
		fail("O vencimento não pode ser anterior à emissão.")
		return
	}
	if _, err := s.st.CreateInvoice(r.Context(), store.Invoice{UserID: sess.User.ID, Number: f.Number, Client: f.Client,
		AmountCents: cents, MultaBP: multaBP, JurosBP: jurosBP, IssueDate: issue, DueDate: due}); err != nil {
		s.serverError(w, err)
		return
	}
	http.Redirect(w, r, "/invoices?m=created", http.StatusSeeOther)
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
		http.Redirect(w, r, "/invoices?m=paid", http.StatusSeeOther)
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
		http.Redirect(w, r, "/invoices?m=deleted", http.StatusSeeOther)
	}
}

type stageStep struct{ Label, State string }

type letterData struct {
	Invoice, Client, Lang, Text string
	Stage                       string
	Steps                       []stageStep
	Mailto, WhatsApp            string
	Days                        int
	Total                       string
	NotDue                      bool
}

func mailtoLink(text string) string {
	subject, body, _ := strings.Cut(text, "\n")
	subject = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(subject, "Assunto:"), "Subject:"))
	esc := func(v string) string { return strings.ReplaceAll(url.QueryEscape(v), "+", "%20") }
	return "mailto:?subject=" + esc(subject) + "&body=" + esc(strings.TrimSpace(body))
}

func whatsappLink(text string) string {
	return "https://wa.me/?text=" + strings.ReplaceAll(url.QueryEscape(text), "+", "%20")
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
	res, err := invoiceParams(*inv).Calculate(inv.AmountCents, inv.DueDate, today(s.cfg.Now()))
	if err != nil {
		s.serverError(w, err)
		return
	}
	stage := latepay.StageFor(res.DaysOverdue)
	lang := letters.ParseLang(r.URL.Query().Get("lang"))
	text, err := letters.Render(lang, letters.Data{
		SenderName: sess.User.Name, ClientName: inv.Client, InvoiceNumber: inv.Number,
		DueDate: inv.DueDate.Format("02/01/2006"), DaysOverdue: res.DaysOverdue,
		Principal: FormatMoney(inv.AmountCents), Multa: FormatMoney(res.MultaCents), Juros: FormatMoney(res.JurosCents),
		Total: FormatMoney(res.TotalCents), MultaRate: FormatPercentBP(inv.MultaBP),
		JurosRate: FormatPercentBP(inv.JurosBP) + " ao mês", Stage: stage,
	})
	if err != nil {
		s.serverError(w, err)
		return
	}
	steps := []stageStep{{"Lembrete cordial", "todo"}, {"Aviso firme", "todo"}, {"Notificação formal", "todo"}}
	for i, st := range []latepay.Stage{latepay.StageFriendly, latepay.StageFirm, latepay.StageFormal} {
		switch {
		case st == stage:
			steps[i].State = "now"
		case st < stage:
			steps[i].State = "done"
		}
	}
	s.render(w, "letter.html", http.StatusOK, page{Title: "Mensagem de cobrança", Active: "invoices", User: &sess.User, CSRF: sess.CSRF,
		Data: letterData{Invoice: inv.Number, Client: inv.Client, Lang: string(lang), Text: text, Stage: stageLabel[stage],
			Steps: steps, Mailto: mailtoLink(text), WhatsApp: whatsappLink(text), Days: res.DaysOverdue, Total: FormatMoney(res.TotalCents), NotDue: stage == latepay.StageNotDue}})
}
