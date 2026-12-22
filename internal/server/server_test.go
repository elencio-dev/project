package server

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/elencio-dev/project/internal/sysinfo"
)

type env struct {
	ts   *httptest.Server
	srv  *Server
	home string
	c    *http.Client
}

func fill(t *testing.T, p string, n int) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, make([]byte, n), 0o644); err != nil {
		t.Fatal(err)
	}
}

func newEnv(t *testing.T) *env {
	t.Helper()
	home := t.TempDir()
	fill(t, filepath.Join(home, ".npm", "_cacache", "a"), 2<<20)
	fill(t, filepath.Join(home, ".gradle", "caches", "b"), 1<<20)
	fill(t, filepath.Join(home, "Documentos", "tese.docx"), 1<<20)
	srv, err := New(Config{Home: home, Roots: []string{home}, Disks: func() []sysinfo.Disk { return []sysinfo.Disk{{Label: "t", Total: 100, Used: 40, Free: 60}} }})
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(srv.Handler())
	srv.AllowHost(strings.TrimPrefix(ts.URL, "http://"))
	t.Cleanup(func() { ts.Close(); srv.Close() })
	jar, _ := cookiejar.New(nil)
	return &env{ts: ts, srv: srv, home: home, c: &http.Client{Jar: jar}}
}

func (e *env) login(t *testing.T) {
	t.Helper()
	r, err := e.c.Get(e.ts.URL + "/?t=" + e.srv.Token())
	if err != nil {
		t.Fatal(err)
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		t.Fatalf("login: %d", r.StatusCode)
	}
}

func (e *env) do(t *testing.T, method, path, body string, hdr map[string]string) (*http.Response, string) {
	t.Helper()
	req, _ := http.NewRequest(method, e.ts.URL+path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	r, err := e.c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Body.Close()
	b, _ := io.ReadAll(r.Body)
	return r, string(b)
}

func (e *env) post(t *testing.T, path, body string) (*http.Response, string) {
	return e.do(t, "POST", path, body, map[string]string{"X-CSRF": e.srv.csrf})
}

func (e *env) scan(t *testing.T) scanState {
	t.Helper()
	if r, b := e.post(t, "/api/scan", `{"days":30}`); r.StatusCode != 202 {
		t.Fatalf("scan: %d %s", r.StatusCode, b)
	}
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		_, b := e.do(t, "GET", "/api/scan", "", nil)
		var st scanState
		_ = json.Unmarshal([]byte(b), &st)
		if st.State == "done" || st.State == "error" {
			return st
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("scan não terminou")
	return scanState{}
}

// clean pede a limpeza e espera terminar.
func (e *env) clean(t *testing.T, ids ...string) cleanState {
	t.Helper()
	body, _ := json.Marshal(map[string][]string{"ids": ids})
	if r, b := e.post(t, "/api/clean", string(body)); r.StatusCode != 202 {
		t.Fatalf("clean: %d %s", r.StatusCode, b)
	}
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		_, b := e.do(t, "GET", "/api/clean", "", nil)
		var st cleanState
		_ = json.Unmarshal([]byte(b), &st)
		if st.State == "done" {
			return st
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("limpeza não terminou")
	return cleanState{}
}

func TestTicketWorksOnceAndExpires(t *testing.T) {
	e := newEnv(t)
	ticket := e.srv.Ticket()
	if r, _ := e.do(t, "GET", "/?t="+ticket, "", nil); r.StatusCode != 200 {
		t.Errorf("primeiro uso: %d", r.StatusCode)
	}
	if r, _ := e.do(t, "GET", "/?t="+ticket, "", nil); r.StatusCode != 401 {
		t.Errorf("segundo uso: %d, esperava 401", r.StatusCode)
	}
	now := time.Now()
	e.srv.cfg.Now = func() time.Time { return now }
	ticket = e.srv.Ticket()
	now = now.Add(ticketTTL + time.Second)
	if e.srv.validToken(ticket) {
		t.Error("ticket vencido não pode valer")
	}
	if e.srv.validToken("") || !e.srv.validToken(e.srv.Token()) {
		t.Error("vazio nunca vale; o token do terminal continua valendo")
	}
}

func TestRequiresTokenCookieAndHost(t *testing.T) {
	e := newEnv(t)
	for _, p := range []string{"/", "/api/system", "/api/scan", "/api/clean"} {
		if r, _ := e.do(t, "GET", p, "", nil); r.StatusCode != 401 {
			t.Errorf("%s sem sessão: %d, esperava 401", p, r.StatusCode)
		}
	}
	if r, _ := e.do(t, "GET", "/?t=errado", "", nil); r.StatusCode != 401 {
		t.Errorf("token errado: %d", r.StatusCode)
	}
	e.login(t)
	if r, b := e.do(t, "GET", "/", "", nil); r.StatusCode != 200 || !strings.Contains(b, e.srv.csrf) {
		t.Errorf("home com sessão: %d", r.StatusCode)
	}
	// Host estranho (DNS rebinding)
	req, _ := http.NewRequest("GET", e.ts.URL+"/api/system", nil)
	req.Host = "evil.example.com"
	r, err := e.c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	r.Body.Close()
	if r.StatusCode != 403 {
		t.Errorf("host inválido: %d, esperava 403", r.StatusCode)
	}
}

func TestPostNeedsCSRFAndSameOrigin(t *testing.T) {
	e := newEnv(t)
	e.login(t)
	if r, _ := e.do(t, "POST", "/api/scan", `{}`, nil); r.StatusCode != 403 {
		t.Errorf("sem CSRF: %d", r.StatusCode)
	}
	if r, _ := e.do(t, "POST", "/api/scan", `{}`, map[string]string{"X-CSRF": "errado"}); r.StatusCode != 403 {
		t.Errorf("CSRF errado: %d", r.StatusCode)
	}
	if r, _ := e.do(t, "POST", "/api/scan", `{}`, map[string]string{"X-CSRF": e.srv.csrf, "Origin": "https://evil.example", "Sec-Fetch-Site": "cross-site"}); r.StatusCode != 403 {
		t.Errorf("origem cruzada: %d", r.StatusCode)
	}
}

func TestSecurityHeaders(t *testing.T) {
	e := newEnv(t)
	r, _ := e.do(t, "GET", "/healthz", "", nil)
	if !strings.Contains(r.Header.Get("Content-Security-Policy"), "default-src 'self'") || r.Header.Get("X-Frame-Options") != "DENY" {
		t.Errorf("cabeçalhos de segurança ausentes: %v", r.Header)
	}
	if !strings.Contains(r.Header.Get("Cache-Control"), "no-store") {
		t.Error("API/HTML devem ser no-store")
	}
}

func TestScanThenCleanOnlyKnownItems(t *testing.T) {
	e := newEnv(t)
	e.login(t)
	st := e.scan(t)
	if st.State != "done" || st.Result == nil || len(st.Result.Items) != 2 {
		t.Fatalf("scan: %+v", st)
	}
	var ids []string
	for _, it := range st.Result.Items {
		ids = append(ids, it.ID)
	}
	// ids inventados e caminhos nunca são aceitos
	bad := e.clean(t, "../../etc", "inexistente")
	if len(bad.Results) != 2 || bad.Estimated != 0 {
		t.Errorf("ids inventados: %+v", bad)
	}
	for _, res := range bad.Results {
		if !strings.Contains(res.Error, "item desconhecido") {
			t.Errorf("ids inventados: %+v", res)
		}
	}
	free := uint64(1000)
	e.srv.cfg.Free = func() uint64 { free += 7; return free }
	out := e.clean(t, ids[0], ids[0])
	if len(out.Results) != 1 || out.Results[0].Error != "" || out.Estimated <= 0 {
		t.Errorf("limpeza: %+v", out)
	}
	if out.Freed != 7 {
		t.Errorf("liberado deve ser o medido no disco, got %d", out.Freed)
	}
	if _, err := os.Stat(filepath.Join(e.home, "Documentos", "tese.docx")); err != nil {
		t.Fatal("arquivo do usuário foi apagado!")
	}
	_, b := e.do(t, "GET", "/api/scan", "", nil)
	var after scanState
	_ = json.Unmarshal([]byte(b), &after)
	if len(after.Result.Items) != 1 {
		t.Errorf("item limpo devia sair da lista: %d", len(after.Result.Items))
	}
	// limpar de novo o mesmo id: já não está no registro
	if again := e.clean(t, ids[0]); !strings.Contains(again.Results[0].Error, "item desconhecido") {
		t.Errorf("reutilização de id: %+v", again)
	}
}

// Rodar com -race: consultar o escaneamento durante a limpeza não pode ler dados pela metade.
func TestStatusDuringCleanIsConsistent(t *testing.T) {
	e := newEnv(t)
	e.login(t)
	st := e.scan(t)
	stop, finished := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(finished)
		for {
			select {
			case <-stop:
				return
			default:
				rec := httptest.NewRecorder()
				e.srv.scanStatus(rec, nil)
				var got scanState
				if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
					t.Error(err)
				}
			}
		}
	}()
	var ids []string
	for _, it := range st.Result.Items {
		ids = append(ids, it.ID)
	}
	e.clean(t, ids...)
	close(stop)
	<-finished
}

func TestCloseFinishesCurrentItemAndStopsBeforeTheNext(t *testing.T) {
	e := newEnv(t)
	started, release := make(chan struct{}), make(chan struct{})
	var interrupted error
	e.srv.cfg.Run = func(ctx context.Context, _ string, args ...string) ([]byte, error) {
		if args[0] == "builder" {
			close(started)
			<-release
			interrupted = ctx.Err()
			return nil, nil
		}
		return []byte(`{"Type":"Build Cache","Reclaimable":"9GB"}`), nil
	}
	e.login(t)
	st := e.scan(t)
	if len(st.Result.Items) != 3 || st.Result.Items[0].Kind != "docker" {
		t.Fatalf("scan: %+v", st.Result)
	}
	body, _ := json.Marshal(map[string][]string{"ids": {st.Result.Items[0].ID, st.Result.Items[1].ID}})
	e.post(t, "/api/clean", string(body))
	<-started
	closed := make(chan struct{})
	go func() { e.srv.Close(); close(closed) }()
	<-e.srv.ctx.Done()
	select {
	case <-closed:
		t.Fatal("Close não esperou o item atual")
	default:
	}
	close(release)
	// A página ainda consegue buscar o resultado, e só então Close volta.
	var last cleanState
	for last.State != "done" {
		_, b := e.do(t, "GET", "/api/clean", "", nil)
		if err := json.Unmarshal([]byte(b), &last); err != nil {
			t.Fatal(err)
		}
	}
	if !last.Closing || !last.Stopped || len(last.Results) != 1 {
		t.Errorf("resultado entregue no encerramento: %+v", last)
	}
	select {
	case <-closed:
	case <-time.After(deliveryGrace / 2):
		t.Fatal("Close devia voltar assim que o resultado é entregue")
	}
	if interrupted != nil {
		t.Errorf("o item atual foi interrompido: %v", interrupted)
	}
	if !e.srv.cleaning.Stopped || len(e.srv.cleaning.Results) != 1 {
		t.Errorf("só o primeiro item devia ter sido apagado: %+v", e.srv.cleaning)
	}
	if _, err := os.Stat(st.Result.Items[1].Path); err != nil {
		t.Error("o segundo item foi apagado depois do pedido de saída")
	}
	if r, _ := e.post(t, "/api/scan", `{}`); r.StatusCode != 409 {
		t.Errorf("depois de fechar, nada novo pode começar: %d", r.StatusCode)
	}
}

func TestCleanValidationAndConflicts(t *testing.T) {
	e := newEnv(t)
	e.login(t)
	for _, body := range []string{`{}`, `{"ids":[]}`, `nao-json`} {
		if r, _ := e.post(t, "/api/clean", body); r.StatusCode != 400 {
			t.Errorf("%q: %d", body, r.StatusCode)
		}
	}
	if r, _ := e.post(t, "/api/scan", `{"days":0}`); r.StatusCode != 400 {
		t.Errorf("days=0: %d", r.StatusCode)
	}
	e.srv.mu.Lock()
	e.srv.scan.State = "running"
	e.srv.mu.Unlock()
	if r, _ := e.post(t, "/api/scan", `{"days":30}`); r.StatusCode != 409 {
		t.Errorf("scan concorrente: %d", r.StatusCode)
	}
	if r, _ := e.post(t, "/api/clean", `{"ids":["x"]}`); r.StatusCode != 409 {
		t.Errorf("clean durante scan: %d", r.StatusCode)
	}
}

func TestSystemDisks(t *testing.T) {
	e := newEnv(t)
	e.login(t)
	_, b := e.do(t, "GET", "/api/system", "", nil)
	if !strings.Contains(b, `"label":"t"`) {
		t.Errorf("disks: %s", b)
	}
}

func TestStaticAssetsServedWithTypes(t *testing.T) {
	e := newEnv(t)
	for path, want := range map[string]string{
		"/static/app.css": "text/css", "/static/app.js": "text/javascript", "/static/icons.svg": "image/svg+xml",
		"/static/fonts/plex-400.woff2": "font/woff2", "/static/favicon.svg": "image/svg+xml",
	} {
		r, _ := e.do(t, "GET", path, "", nil)
		if r.StatusCode != 200 || !strings.HasPrefix(r.Header.Get("Content-Type"), want) {
			t.Errorf("%s: %d %q (esperava %s)", path, r.StatusCode, r.Header.Get("Content-Type"), want)
		}
	}
}

func TestIndexHasNoInlineScriptOrStyle(t *testing.T) {
	b, err := webFS.ReadFile("web/index.html")
	if err != nil {
		t.Fatal(err)
	}
	h := strings.ToLower(string(b))
	for _, bad := range []string{"style=", "<style", "onclick=", "javascript:"} {
		if strings.Contains(h, bad) {
			t.Errorf("index.html contém %q, incompatível com a CSP", bad)
		}
	}
	if strings.Count(h, "<script") != 1 || !strings.Contains(h, `<script src="/static/app.js">`) {
		t.Error("só o script externo é permitido")
	}
}

func TestUIUsesTextContentForUntrustedData(t *testing.T) {
	b, err := webFS.ReadFile("web/app.js")
	if err != nil {
		t.Fatal(err)
	}
	js := string(b)
	for _, bad := range []string{"innerHTML", "outerHTML", "insertAdjacentHTML", "document.write", "eval("} {
		if strings.Contains(js, bad) {
			t.Errorf("app.js usa %s: nomes de arquivo viriam sem escape", bad)
		}
	}
}
