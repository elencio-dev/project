package web

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/elencio-dev/project/internal/store"
)

var fixedNow = time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)

func newTestServer(t *testing.T, mod func(*Config)) *httptest.Server {
	t.Helper()
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	cfg := Config{AllowRegistration: true, BcryptCost: 4,
		Now: func() time.Time { return fixedNow }, Logger: slog.New(slog.NewTextHandler(io.Discard, nil))}
	if mod != nil {
		mod(&cfg)
	}
	s, err := New(st, cfg)
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(s.Handler())
	t.Cleanup(ts.Close)
	return ts
}

func client(t *testing.T) *http.Client {
	jar, _ := cookiejar.New(nil)
	return &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

func body(t *testing.T, r *http.Response) string {
	t.Helper()
	defer r.Body.Close()
	b, _ := io.ReadAll(r.Body)
	return string(b)
}

func register(t *testing.T, c *http.Client, ts *httptest.Server, email string) {
	t.Helper()
	r, err := c.PostForm(ts.URL+"/register", url.Values{"name": {"Ana"}, "email": {email}, "password": {"uma-senha-longa-123"}})
	if err != nil {
		t.Fatal(err)
	}
	if r.StatusCode != http.StatusSeeOther {
		t.Fatalf("registo: status %d: %s", r.StatusCode, body(t, r))
	}
}

var csrfRe = regexp.MustCompile(`name="csrf" value="([^"]+)"`)

func csrfToken(t *testing.T, c *http.Client, ts *httptest.Server) string {
	t.Helper()
	r, _ := c.Get(ts.URL + "/invoices/new")
	m := csrfRe.FindStringSubmatch(body(t, r))
	if m == nil {
		t.Fatal("token csrf não encontrado")
	}
	return m[1]
}

func addInvoice(t *testing.T, c *http.Client, ts *httptest.Server, number, due string) {
	t.Helper()
	r, err := c.PostForm(ts.URL+"/invoices/new", url.Values{"csrf": {csrfToken(t, c, ts)}, "number": {number}, "client": {"ACME <b>Lda</b>"},
		"amount": {"1.000,00"}, "multa": {"2"}, "juros": {"1"}, "issue": {"2026-01-01"}, "due": {due}})
	if err != nil {
		t.Fatal(err)
	}
	if r.StatusCode != http.StatusSeeOther {
		t.Fatalf("criar fatura: %d %s", r.StatusCode, body(t, r))
	}
}

func TestParseMoney(t *testing.T) {
	ok := map[string]int64{"1234,56": 123456, "1234.56": 123456, "1 234,5": 123450, "10": 1000, "0,01": 1}
	for in, want := range ok {
		if got, err := ParseMoney(in); err != nil || got != want {
			t.Errorf("%q: got %d, %v; want %d", in, got, err, want)
		}
	}
	for _, in := range []string{"", "-5", "abc", "1,234,56", "1,234", "0", "0,00", "99999999999999", "1e3", "+5"} {
		if _, err := ParseMoney(in); err == nil {
			t.Errorf("%q devia ser rejeitado", in)
		}
	}
}

func TestFormatMoney(t *testing.T) {
	for in, want := range map[int64]string{0: "R$ 0,00", 5: "R$ 0,05", 123456: "R$ 1.234,56", 100000000: "R$ 1.000.000,00"} {
		if got := FormatMoney(in); got != want {
			t.Errorf("%d: got %q, want %q", in, got, want)
		}
	}
	for in, want := range map[int]string{200: "2%", 100: "1%", 150: "1,5%", 1065: "10,65%", 0: "0%", 5: "0,05%"} {
		if got := FormatPercentBP(in); got != want {
			t.Errorf("FormatPercentBP(%d) = %q, want %q", in, got, want)
		}
	}
}

func TestParseMoneyBrazilianFormats(t *testing.T) {
	ok := map[string]int64{"1234,56": 123456, "1.234,56": 123456, "1234.56": 123456, "R$ 1.000,00": 100000, "1 234,5": 123450, "10": 1000, "0,01": 1}
	for in, want := range ok {
		if got, err := ParseMoney(in); err != nil || got != want {
			t.Errorf("%q: got %d, %v; want %d", in, got, err, want)
		}
	}
	for _, in := range []string{"", "-5", "abc", "1,234,56", "1,234", "1.234", "0", "0,00", "1e3", "+5", "99999999999999"} {
		if _, err := ParseMoney(in); err == nil {
			t.Errorf("%q devia falhar", in)
		}
	}
}

func TestParsePercentBP(t *testing.T) {
	ok := map[string]int{"2": 200, "2,5": 250, "1.25": 125, "0": 0, "10%": 1000, "100": 10000}
	for in, want := range ok {
		if got, err := ParsePercentBP(in); err != nil || got != want {
			t.Errorf("%q: got %d, %v; want %d", in, got, err, want)
		}
	}
	for _, in := range []string{"", "x", "-1", "101", "1,234", "1,2,3"} {
		if _, err := ParsePercentBP(in); err == nil {
			t.Errorf("%q devia falhar", in)
		}
	}
}

func TestSecurityHeaders(t *testing.T) {
	ts := newTestServer(t, nil)
	r, _ := http.Get(ts.URL + "/login")
	for _, h := range []string{"Content-Security-Policy", "X-Content-Type-Options", "X-Frame-Options", "Referrer-Policy"} {
		if r.Header.Get(h) == "" {
			t.Errorf("falta cabeçalho %s", h)
		}
	}
	if !strings.Contains(r.Header.Get("Content-Security-Policy"), "frame-ancestors 'none'") {
		t.Error("CSP sem frame-ancestors")
	}
}

func TestProtectedRoutesRedirectToLogin(t *testing.T) {
	ts := newTestServer(t, nil)
	c := client(t)
	for _, p := range []string{"/invoices", "/invoices/new", "/invoices/1/letter"} {
		r, _ := c.Get(ts.URL + p)
		if r.StatusCode != http.StatusSeeOther || r.Header.Get("Location") != "/login" {
			t.Errorf("%s: %d %s", p, r.StatusCode, r.Header.Get("Location"))
		}
	}
}

func TestFullFlowOverdueInterestAndEscaping(t *testing.T) {
	ts := newTestServer(t, nil)
	c := client(t)
	register(t, c, ts, "ana@example.com")
	addInvoice(t, c, ts, "FT 1", "2026-01-31") // vencida há 29 dias em 2026-03-01 -> multa 2% = 20,00; juros 1% a.m. * 29/30 = 9,67
	r, _ := c.Get(ts.URL + "/invoices")
	html := body(t, r)
	for _, want := range []string{"FT 1", "Atraso de 29 dia(s)", "R$ 20,00", "R$ 9,67", "R$ 1.029,67", "Notificação formal"} {
		if !strings.Contains(html, want) {
			t.Errorf("dashboard sem %q", want)
		}
	}
	if strings.Contains(html, "<b>Lda</b>") || !strings.Contains(html, "&lt;b&gt;Lda&lt;/b&gt;") {
		t.Error("o nome do cliente tem de ser escapado (XSS)")
	}
	// carta
	r, _ = c.Get(ts.URL + "/invoices/1/letter?lang=en")
	letter := body(t, r)
	if r.StatusCode != 200 || !strings.Contains(letter, "Payment demand") || !strings.Contains(letter, "R$ 1.029,67") || !strings.Contains(letter, "1% ao mês") {
		t.Errorf("carta inesperada (%d)", r.StatusCode)
	}
}

func TestCSRFRequiredOnPost(t *testing.T) {
	ts := newTestServer(t, nil)
	c := client(t)
	register(t, c, ts, "ana@example.com")
	r, _ := c.PostForm(ts.URL+"/invoices/new", url.Values{"number": {"1"}, "client": {"c"}, "amount": {"1"}, "multa": {"2"}, "juros": {"1"}, "issue": {"2026-01-01"}, "due": {"2026-01-31"}})
	if r.StatusCode != http.StatusForbidden {
		t.Errorf("sem csrf devia ser 403, got %d", r.StatusCode)
	}
	r, _ = c.PostForm(ts.URL+"/invoices/new", url.Values{"csrf": {"errado"}, "number": {"1"}})
	if r.StatusCode != http.StatusForbidden {
		t.Errorf("csrf errado devia ser 403, got %d", r.StatusCode)
	}
}

func TestCrossOriginPostRejected(t *testing.T) {
	ts := newTestServer(t, nil)
	req, _ := http.NewRequest("POST", ts.URL+"/login", strings.NewReader("email=a@b.pt&password=x"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Origin", "https://evil.example")
	r, _ := http.DefaultClient.Do(req)
	if r.StatusCode != http.StatusForbidden {
		t.Errorf("got %d, want 403", r.StatusCode)
	}
}

func TestUsersCannotAccessEachOthersInvoices(t *testing.T) {
	ts := newTestServer(t, nil)
	a, b := client(t), client(t)
	register(t, a, ts, "a@example.com")
	register(t, b, ts, "b@example.com")
	addInvoice(t, a, ts, "SECRETA", "2026-01-31")
	tok := csrfToken(t, b, ts)
	if r, _ := b.Get(ts.URL + "/invoices/1/letter"); r.StatusCode != http.StatusNotFound {
		t.Errorf("letter de outro utilizador: %d", r.StatusCode)
	}
	for _, act := range []string{"paid", "delete"} {
		r, _ := b.PostForm(ts.URL+"/invoices/1/"+act, url.Values{"csrf": {tok}})
		if r.StatusCode != http.StatusNotFound {
			t.Errorf("%s de outro utilizador: %d", act, r.StatusCode)
		}
	}
	r, _ := b.Get(ts.URL + "/invoices")
	if strings.Contains(body(t, r), "SECRETA") {
		t.Error("b vê a fatura de a")
	}
	// a continua a ver e consegue marcar como paga
	r, _ = a.PostForm(ts.URL+"/invoices/1/paid", url.Values{"csrf": {csrfToken(t, a, ts)}})
	if r.StatusCode != http.StatusSeeOther {
		t.Errorf("a marcar paga: %d", r.StatusCode)
	}
	r, _ = a.Get(ts.URL + "/invoices")
	if !strings.Contains(body(t, r), "Paga") {
		t.Error("fatura devia aparecer como paga")
	}
}

func TestLoginAndLogout(t *testing.T) {
	ts := newTestServer(t, nil)
	c := client(t)
	register(t, c, ts, "ana@example.com")
	tok := csrfToken(t, c, ts)
	r, _ := c.PostForm(ts.URL+"/logout", url.Values{"csrf": {tok}})
	if r.StatusCode != http.StatusSeeOther {
		t.Fatalf("logout: %d", r.StatusCode)
	}
	if r, _ := c.Get(ts.URL + "/invoices"); r.StatusCode != http.StatusSeeOther {
		t.Error("depois do logout /invoices devia redirecionar")
	}
	bad, _ := c.PostForm(ts.URL+"/login", url.Values{"email": {"ana@example.com"}, "password": {"errada-errada"}})
	if bad.StatusCode != http.StatusUnauthorized || !strings.Contains(body(t, bad), "incorretos") {
		t.Errorf("login errado: %d", bad.StatusCode)
	}
	unknown, _ := c.PostForm(ts.URL+"/login", url.Values{"email": {"nao@existe.pt"}, "password": {"errada-errada"}})
	if unknown.StatusCode != http.StatusUnauthorized {
		t.Errorf("utilizador desconhecido: %d", unknown.StatusCode)
	}
	good, _ := c.PostForm(ts.URL+"/login", url.Values{"email": {"ANA@example.com"}, "password": {"uma-senha-longa-123"}})
	if good.StatusCode != http.StatusSeeOther {
		t.Errorf("login correto: %d", good.StatusCode)
	}
}

func TestSessionCookieFlags(t *testing.T) {
	ts := newTestServer(t, func(c *Config) { c.SecureCookies = true })
	r, _ := client(t).PostForm(ts.URL+"/register", url.Values{"name": {"Ana"}, "email": {"a@example.com"}, "password": {"uma-senha-longa-123"}})
	var ck *http.Cookie
	for _, c := range r.Cookies() {
		if c.Name == cookieName {
			ck = c
		}
	}
	if ck == nil || !ck.HttpOnly || !ck.Secure || ck.SameSite != http.SameSiteLaxMode {
		t.Errorf("cookie inseguro: %+v", ck)
	}
	if r.Header.Get("Strict-Transport-Security") == "" {
		t.Error("falta HSTS com cookies seguros")
	}
}

func TestRegistrationValidationAndDuplicates(t *testing.T) {
	ts := newTestServer(t, nil)
	c := client(t)
	cases := []url.Values{
		{"name": {""}, "email": {"a@b.pt"}, "password": {"uma-senha-longa-123"}},
		{"name": {"A"}, "email": {"nao-e-email"}, "password": {"uma-senha-longa-123"}},
		{"name": {"A"}, "email": {"a@b.pt"}, "password": {"curta"}},
		{"name": {"A"}, "email": {"Fulano <a@b.pt>"}, "password": {"uma-senha-longa-123"}},
	}
	for i, v := range cases {
		r, _ := c.PostForm(ts.URL+"/register", v)
		if r.StatusCode != http.StatusUnprocessableEntity {
			t.Errorf("caso %d: got %d", i, r.StatusCode)
		}
	}
	register(t, client(t), ts, "dup@example.com")
	r, _ := client(t).PostForm(ts.URL+"/register", url.Values{"name": {"X"}, "email": {"dup@example.com"}, "password": {"uma-senha-longa-123"}})
	if r.StatusCode != http.StatusUnprocessableEntity {
		t.Errorf("duplicado: %d", r.StatusCode)
	}
}

func TestRegistrationCanBeDisabled(t *testing.T) {
	ts := newTestServer(t, func(c *Config) { c.AllowRegistration = false })
	if r, _ := http.Get(ts.URL + "/register"); r.StatusCode != http.StatusNotFound {
		t.Errorf("got %d", r.StatusCode)
	}
}

func TestLoginRateLimit(t *testing.T) {
	ts := newTestServer(t, nil)
	c := client(t)
	var last int
	for i := 0; i < 12; i++ {
		r, _ := c.PostForm(ts.URL+"/login", url.Values{"email": {"a@b.pt"}, "password": {"errada-errada"}})
		last = r.StatusCode
	}
	if last != http.StatusTooManyRequests {
		t.Errorf("esperava 429 após muitas tentativas, got %d", last)
	}
}

func TestInvoiceValidation(t *testing.T) {
	ts := newTestServer(t, nil)
	c := client(t)
	register(t, c, ts, "ana@example.com")
	tok := csrfToken(t, c, ts)
	bad := []url.Values{
		{"number": {""}, "client": {"c"}, "amount": {"1"}, "multa": {"2"}, "juros": {"1"}, "issue": {"2026-01-01"}, "due": {"2026-01-31"}},
		{"number": {"1"}, "client": {"c"}, "amount": {"-1"}, "multa": {"2"}, "juros": {"1"}, "issue": {"2026-01-01"}, "due": {"2026-01-31"}},
		{"number": {"1"}, "client": {"c"}, "amount": {"1"}, "multa": {"2"}, "juros": {"1"}, "issue": {"2026-02-01"}, "due": {"2026-01-31"}},
		{"number": {"1"}, "client": {"c"}, "amount": {"1"}, "multa": {"2"}, "juros": {"1"}, "issue": {"xx"}, "due": {"2026-01-31"}},
		{"number": {"1"}, "client": {"c"}, "amount": {"1"}, "multa": {"101"}, "juros": {"1"}, "issue": {"2026-01-01"}, "due": {"2026-01-31"}},
		{"number": {"1"}, "client": {"c"}, "amount": {"1"}, "multa": {"2"}, "juros": {"abc"}, "issue": {"2026-01-01"}, "due": {"2026-01-31"}},
		{"number": {"1"}, "client": {"c"}, "amount": {"1"}, "issue": {"2026-01-01"}, "due": {"2026-01-31"}}, // sem multa/juros
	}
	for i, v := range bad {
		v.Set("csrf", tok)
		r, _ := c.PostForm(ts.URL+"/invoices/new", v)
		if r.StatusCode != http.StatusUnprocessableEntity {
			t.Errorf("caso %d: got %d", i, r.StatusCode)
		}
	}
}

func TestHealthz(t *testing.T) {
	ts := newTestServer(t, nil)
	r, _ := http.Get(ts.URL + "/healthz")
	if r.StatusCode != 200 || body(t, r) != "ok" {
		t.Error("healthz")
	}
}

func TestStaticServedWithoutNoStore(t *testing.T) {
	ts := newTestServer(t, nil)
	r, _ := http.Get(ts.URL + "/static/app.css")
	if r.StatusCode != 200 || r.Header.Get("Cache-Control") == "no-store" {
		t.Errorf("static: %d %q", r.StatusCode, r.Header.Get("Cache-Control"))
	}
}

func postWith(t *testing.T, ts *httptest.Server, hdr map[string]string) int {
	t.Helper()
	req, _ := http.NewRequest("POST", ts.URL+"/login", strings.NewReader("email=a@b.pt&password=errada-errada"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	r, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Body.Close()
	return r.StatusCode
}

func TestOriginPolicy(t *testing.T) {
	ts := newTestServer(t, func(c *Config) { c.TrustedOrigins = []string{"https://elencio-dev.github.io"} })
	cases := []struct {
		name string
		hdr  map[string]string
		deny bool
	}{
		{"sem cabeçalhos (curl)", nil, false},
		{"Sec-Fetch-Site same-origin mesmo com Host diferente (proxy)", map[string]string{"Sec-Fetch-Site": "same-origin", "Origin": "https://app.proxy.example"}, false},
		{"Sec-Fetch-Site cross-site", map[string]string{"Sec-Fetch-Site": "cross-site", "Origin": "https://evil.example"}, true},
		{"Origin estranha sem Sec-Fetch-Site", map[string]string{"Origin": "https://evil.example"}, true},
		{"origem confiável (GitHub Pages)", map[string]string{"Origin": "https://elencio-dev.github.io"}, false},
	}
	for _, c := range cases {
		got := postWith(t, ts, c.hdr)
		if (got == http.StatusForbidden) != c.deny {
			t.Errorf("%s: status %d, deny=%v", c.name, got, c.deny)
		}
	}
}

func TestInvalidTrustedOriginRejectedAtStartup(t *testing.T) {
	st, _ := store.Open(":memory:")
	defer st.Close()
	if _, err := New(st, Config{TrustedOrigins: []string{"não é uma origem"}, BcryptCost: 4}); err == nil {
		t.Error("esperava erro para origem inválida")
	}
}

func TestTemplatesHaveNoInlineStyles(t *testing.T) {
	entries, err := templateFS.ReadDir("templates")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		b, _ := templateFS.ReadFile("templates/" + e.Name())
		if regexp.MustCompile(`\sstyle\s*=`).Match(b) {
			t.Errorf("%s: atributo style inline viola a CSP (use classes)", e.Name())
		}
		if regexp.MustCompile(`<script[^>]*>[^<]`).Match(b) {
			t.Errorf("%s: script inline viola a CSP", e.Name())
		}
	}
}

func TestDemoDataFiltersAndFlash(t *testing.T) {
	ts := newTestServer(t, nil)
	c := client(t)
	register(t, c, ts, "ana@example.com")
	r, _ := c.Get(ts.URL + "/invoices")
	if h := body(t, r); !strings.Contains(h, "Ver com dados de exemplo") || !strings.Contains(h, "Você ainda não tem faturas") {
		t.Error("estado vazio sem convite para dados de exemplo")
	}
	tok := csrfToken(t, c, ts)
	r, _ = c.PostForm(ts.URL+"/invoices/demo", url.Values{"csrf": {tok}})
	if r.StatusCode != http.StatusSeeOther || r.Header.Get("Location") != "/invoices?m=demo" {
		t.Fatalf("demo: %d %s", r.StatusCode, r.Header.Get("Location"))
	}
	// segunda vez não duplica
	_, _ = c.PostForm(ts.URL+"/invoices/demo", url.Values{"csrf": {tok}})
	r, _ = c.Get(ts.URL + "/invoices?m=demo")
	all := body(t, r)
	if strings.Count(all, "<small>EXEMPLO-00") != 3 || !strings.Contains(all, "faturas de exemplo") {
		t.Errorf("demo devia criar exatamente 3 faturas e mostrar mensagem")
	}
	r, _ = c.Get(ts.URL + "/invoices?f=late")
	late := body(t, r)
	if !strings.Contains(late, "EXEMPLO-001") || !strings.Contains(late, "EXEMPLO-002") || strings.Contains(late, "EXEMPLO-003") {
		t.Error("filtro 'late' devia mostrar só as duas em atraso")
	}
	r, _ = c.Get(ts.URL + "/invoices?f=open")
	if open := body(t, r); !strings.Contains(open, "EXEMPLO-003") || strings.Contains(open, "EXEMPLO-001") {
		t.Error("filtro 'open' devia mostrar só a que ainda vai vencer")
	}
	r, _ = c.Get(ts.URL + "/invoices?f=paid")
	if !strings.Contains(body(t, r), "Nenhuma fatura neste filtro") {
		t.Error("filtro 'paid' vazio devia explicar")
	}
	r, _ = c.Get(ts.URL + "/invoices?f=%27%3Cscript%3E")
	if strings.Contains(body(t, r), "<script>") {
		t.Error("filtro inválido deve ser ignorado")
	}
}

func TestLetterStageAndMailto(t *testing.T) {
	ts := newTestServer(t, nil)
	c := client(t)
	register(t, c, ts, "ana@example.com")
	addInvoice(t, c, ts, "FT 9", "2026-01-31") // 29 dias -> formal
	r, _ := c.Get(ts.URL + "/invoices/1/letter")
	h := body(t, r)
	if !strings.Contains(h, `class="now" aria-current="step">Notificação formal`) || !strings.Contains(h, `class="done">Lembrete cordial`) {
		t.Error("stepper de estágios incorreto")
	}
	if !strings.Contains(h, "mailto:?subject=Notifica") || !strings.Contains(h, "&amp;body=") {
		t.Errorf("link mailto em falta")
	}
	if !strings.Contains(h, "https://wa.me/?text=") {
		t.Error("link do WhatsApp em falta")
	}
	// não vencida: aviso em vez do stepper
	addInvoice(t, c, ts, "FT 10", "2026-06-30")
	r, _ = c.Get(ts.URL + "/invoices/2/letter")
	if h := body(t, r); !strings.Contains(h, "ainda não venceu") || strings.Contains(h, "stepper") {
		t.Error("fatura não vencida deve mostrar aviso")
	}
}

func TestMailtoLink(t *testing.T) {
	got := mailtoLink("Assunto: Olá mundo\n\nCorpo & mais\nlinha 2")
	want := "mailto:?subject=Ol%C3%A1%20mundo&body=Corpo%20%26%20mais%0Alinha%202"
	if got != want {
		t.Errorf("got %q\nwant %q", got, want)
	}
}

func TestRateLimitUsesTrustedClientIPHeader(t *testing.T) {
	ts := newTestServer(t, func(c *Config) { c.ClientIPHeader = "Fly-Client-IP" })
	send := func(ip string) int {
		req, _ := http.NewRequest("POST", ts.URL+"/login", strings.NewReader("email=a@b.pt&password=errada-errada"))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Fly-Client-IP", ip)
		r, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		r.Body.Close()
		return r.StatusCode
	}
	for i := 0; i < 10; i++ {
		send("203.0.113.7")
	}
	if got := send("203.0.113.7"); got != http.StatusTooManyRequests {
		t.Errorf("mesmo IP devia estar limitado, got %d", got)
	}
	if got := send("203.0.113.8"); got == http.StatusTooManyRequests {
		t.Errorf("outro IP não devia estar limitado")
	}
	// valor inválido no cabeçalho é ignorado (cai para RemoteAddr)
	if got := send("não-é-ip"); got == http.StatusForbidden {
		t.Errorf("cabeçalho inválido não devia causar 403")
	}
}

func TestCustomContractRatesAreUsed(t *testing.T) {
	ts := newTestServer(t, nil)
	c := client(t)
	register(t, c, ts, "ana@example.com")
	// R$ 1.000, multa 5%, juros 2% ao mês, 29 dias: multa 50,00; juros 19,33 (1000*2%*29/30 = 19,333)
	r, err := c.PostForm(ts.URL+"/invoices/new", url.Values{"csrf": {csrfToken(t, c, ts)}, "number": {"X1"}, "client": {"Cli"},
		"amount": {"1.000,00"}, "multa": {"5"}, "juros": {"2"}, "issue": {"2026-01-01"}, "due": {"2026-01-31"}})
	if err != nil || r.StatusCode != http.StatusSeeOther {
		t.Fatalf("criar: %v %v", err, r)
	}
	h := body(t, mustGet(t, c, ts.URL+"/invoices"))
	for _, want := range []string{"R$ 50,00", "R$ 19,33", "R$ 1.069,33"} {
		if !strings.Contains(h, want) {
			t.Errorf("dashboard sem %q", want)
		}
	}
}

func mustGet(t *testing.T, c *http.Client, u string) *http.Response {
	t.Helper()
	r, err := c.Get(u)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestStaticAssetsAndIcons(t *testing.T) {
	ts := newTestServer(t, nil)
	for path, wantType := range map[string]string{
		"/static/fonts/poppins-400.woff2": "font/woff2",
		"/static/icons.svg":               "image/svg+xml",
	} {
		r := mustGet(t, http.DefaultClient, ts.URL+path)
		if r.StatusCode != 200 {
			t.Errorf("%s: %d", path, r.StatusCode)
			continue
		}
		if ct := r.Header.Get("Content-Type"); !strings.HasPrefix(ct, wantType) {
			t.Errorf("%s: content-type %q, want %q", path, ct, wantType)
		}
		if cc := r.Header.Get("Cache-Control"); !strings.Contains(cc, "max-age") {
			t.Errorf("%s: sem cache (%q)", path, cc)
		}
		r.Body.Close()
	}
	css := body(t, mustGet(t, http.DefaultClient, ts.URL+"/static/app.css"))
	if !strings.Contains(css, "font-family:Poppins") || !strings.Contains(css, "--font:Poppins") {
		t.Error("CSS deve usar Poppins")
	}
}
