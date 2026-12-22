// Package server expõe a interface web local do Faxina.
//
// Modelo de ameaça: o servidor roda no seu computador e APAGA arquivos. Outra
// página aberta no navegador (ou um site malicioso) não pode acioná-lo. Por isso:
//   - escuta só em loopback e confere o cabeçalho Host (contra DNS rebinding);
//   - exige um token aleatório impresso no terminal, trocado por um cookie
//     HttpOnly + SameSite=Strict; o link passado ao navegador leva outro, de uso
//     único e curta duração, porque argumentos de processo são visíveis a todos;
//   - exige um token CSRF em todo POST e bloqueia origens cruzadas;
//   - o cliente só envia IDs; os caminhos vêm do registro do último escaneamento.
package server

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"html/template"
	"io/fs"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/elencio-dev/project/internal/cleaner"
	"github.com/elencio-dev/project/internal/dockerinfo"
	"github.com/elencio-dev/project/internal/model"
	"github.com/elencio-dev/project/internal/scanner"
	"github.com/elencio-dev/project/internal/sysinfo"
)

//go:embed web
var webFS embed.FS

// Config reúne as dependências do servidor.
type Config struct {
	Home  string
	Roots []string
	Run   dockerinfo.Runner
	Now   func() time.Time
	Disks func() []sysinfo.Disk
	Free  func() uint64 // espaço livre onde a limpeza acontece
}

type scanState struct {
	State    string          `json:"state"` // idle | running | done | error
	Stage    string          `json:"stage"`
	Found    int             `json:"found"`
	Days     int             `json:"days"`
	Error    string          `json:"error,omitempty"`
	Result   *scanner.Result `json:"result,omitempty"`
	Started  time.Time       `json:"started"`
	Finished time.Time       `json:"finished"`
}

type cleanResult struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Group   string `json:"group,omitempty"` // projeto, para distinguir vários node_modules
	Path    string `json:"path,omitempty"`
	Bytes   int64  `json:"bytes"` // estimativa do escaneamento
	Error   string `json:"error,omitempty"`
	Partial bool   `json:"partial,omitempty"` // algo foi apagado, mas não tudo
}

type cleanState struct {
	State     string        `json:"state"` // idle | running | done
	Current   string        `json:"current,omitempty"`
	Total     int           `json:"total"`
	Results   []cleanResult `json:"results"`
	Estimated int64         `json:"estimated"` // soma das estimativas do que foi apagado
	Freed     int64         `json:"freed"`     // quanto o espaço livre aumentou de verdade
	Stopped   bool          `json:"stopped,omitempty"`
	Closing   bool          `json:"closing,omitempty"` // o Faxina está encerrando
}

// ticketTTL é a validade do link entregue ao navegador na abertura automática.
const ticketTTL = 2 * time.Minute

// deliveryGrace é quanto Close espera a página buscar o resultado da última limpeza.
// Abas em segundo plano só consultam cerca de uma vez por segundo.
const deliveryGrace = 3 * time.Second

// Server é o handler HTTP.
type Server struct {
	cfg     Config
	token   string
	session string
	csrf    string
	index   *template.Template
	ctx     context.Context
	cancel  context.CancelFunc

	mu       sync.Mutex
	hosts    map[string]bool
	scan     scanState
	registry map[string]model.Item
	cleaning cleanState
	ticket   string // token de uso único; vazio depois de usado
	expires  time.Time
	jobs     sync.WaitGroup // escaneamento ou limpeza em andamento

	delivered     chan struct{} // fechado quando o resultado final é entregue durante o encerramento
	deliveredOnce sync.Once
}

func randHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

// New cria o servidor com tokens aleatórios.
func New(cfg Config) (*Server, error) {
	t, err := template.ParseFS(webFS, "web/index.html")
	if err != nil {
		return nil, err
	}
	if cfg.Disks == nil {
		cfg.Disks = sysinfo.Disks
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.Free == nil {
		cfg.Free = func() uint64 { return sysinfo.FreeBytes(append([]string{"/", cfg.Home}, cfg.Roots...)...) }
	}
	ctx, cancel := context.WithCancel(context.Background())
	return &Server{cfg: cfg, token: randHex(24), session: randHex(24), csrf: randHex(24), index: t,
		ctx: ctx, cancel: cancel, hosts: map[string]bool{}, registry: map[string]model.Item{},
		scan: scanState{State: "idle", Days: 30}, cleaning: cleanState{State: "idle"},
		delivered: make(chan struct{})}, nil
}

// Token é o segredo da URL de acesso, para mostrar só no terminal.
func (s *Server) Token() string { return s.token }

// Ticket cria um token que vale uma única vez e por pouco tempo.
func (s *Server) Ticket() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ticket, s.expires = randHex(24), s.cfg.Now().Add(ticketTTL)
	return s.ticket
}

// validToken aceita o token do terminal ou o ticket, que é consumido.
func (s *Server) validToken(t string) bool {
	if eq(t, s.token) {
		return true
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ticket == "" || !eq(t, s.ticket) {
		return false
	}
	s.ticket = ""
	return s.cfg.Now().Before(s.expires)
}

// Close cancela o escaneamento e espera a limpeza terminar o item atual. Os itens
// seguintes não são apagados. Se havia limpeza, dá tempo para a página mostrar o resultado:
// o servidor HTTP deve continuar no ar até Close voltar.
func (s *Server) Close() {
	s.mu.Lock() // impede que uma operação comece entre o cancelamento e a espera
	s.cancel()
	cleaning := s.cleaning.State == "running"
	s.mu.Unlock()
	s.jobs.Wait()
	if !cleaning {
		return
	}
	select {
	case <-s.delivered:
	case <-time.After(deliveryGrace):
	}
}

// begin reserva a única vaga de operação. Deve ser chamado com s.mu travado.
func (s *Server) begin() bool {
	if s.ctx.Err() != nil || s.scan.State == "running" || s.cleaning.State == "running" {
		return false
	}
	s.jobs.Add(1)
	return true
}

// AllowHost registra um valor aceito no cabeçalho Host (ex.: 127.0.0.1:5000).
func (s *Server) AllowHost(h string) {
	s.mu.Lock()
	s.hosts[strings.ToLower(h)] = true
	s.mu.Unlock()
}

// Handler monta as rotas e os middlewares.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	sub, _ := fs.Sub(webFS, "web")
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(sub))))
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) })
	mux.HandleFunc("GET /{$}", s.home)
	mux.HandleFunc("GET /api/system", s.authed(s.system))
	mux.HandleFunc("GET /api/scan", s.authed(s.scanStatus))
	mux.HandleFunc("POST /api/scan", s.authed(s.csrfOnly(s.scanStart)))
	mux.HandleFunc("GET /api/clean", s.authed(s.cleanStatus))
	mux.HandleFunc("POST /api/clean", s.authed(s.csrfOnly(s.cleanStart)))

	cop := http.NewCrossOriginProtection()
	return s.hostCheck(s.secure(cop.Handler(http.MaxBytesHandler(mux, 1<<20))))
}

func (s *Server) hostCheck(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		ok := s.hosts[strings.ToLower(r.Host)]
		s.mu.Unlock()
		if !ok {
			http.Error(w, "host não permitido", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) secure(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		if strings.HasPrefix(r.URL.Path, "/static/") {
			h.Set("Cache-Control", "public, max-age=3600")
		} else {
			h.Set("Cache-Control", "no-store")
		}
		next.ServeHTTP(w, r)
	})
}

func eq(a, b string) bool { return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1 }

func (s *Server) hasSession(r *http.Request) bool {
	c, err := r.Cookie("faxina")
	return err == nil && eq(c.Value, s.session)
}

func (s *Server) authed(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.hasSession(r) {
			http.Error(w, "não autorizado", http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}

func (s *Server) csrfOnly(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !eq(r.Header.Get("X-CSRF"), s.csrf) {
			http.Error(w, "token CSRF inválido", http.StatusForbidden)
			return
		}
		next(w, r)
	}
}

func (s *Server) home(w http.ResponseWriter, r *http.Request) {
	if t := r.URL.Query().Get("t"); t != "" {
		if !s.validToken(t) {
			http.Error(w, "Link inválido ou já usado. Abra o link que o Faxina imprimiu no terminal.", http.StatusUnauthorized)
			return
		}
		http.SetCookie(w, &http.Cookie{Name: "faxina", Value: s.session, Path: "/", HttpOnly: true,
			SameSite: http.SameSiteStrictMode})
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	if !s.hasSession(r) {
		http.Error(w, "Abra o link com token que o Faxina imprimiu no terminal.", http.StatusUnauthorized)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = s.index.Execute(w, map[string]string{"CSRF": s.csrf})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func (s *Server) system(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"disks": s.cfg.Disks()})
}

func (s *Server) scanStatus(w http.ResponseWriter, _ *http.Request) {
	s.mu.Lock()
	st := s.scan
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, st)
}

func (s *Server) scanStart(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Days int `json:"days"`
	}
	req.Days = 30
	if r.ContentLength != 0 {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "JSON inválido", http.StatusBadRequest)
			return
		}
	}
	if req.Days < 1 || req.Days > 3650 {
		http.Error(w, "days deve estar entre 1 e 3650", http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	if !s.begin() {
		s.mu.Unlock()
		http.Error(w, "já existe uma operação em andamento", http.StatusConflict)
		return
	}
	s.scan = scanState{State: "running", Stage: "Iniciando…", Days: req.Days, Started: s.cfg.Now()}
	s.registry = map[string]model.Item{}
	s.mu.Unlock()

	go s.runScan(req.Days)
	writeJSON(w, http.StatusAccepted, map[string]string{"state": "running"})
}

func (s *Server) runScan(days int) {
	defer s.jobs.Done()
	sc := &scanner.Scanner{Home: s.cfg.Home, Roots: s.cfg.Roots, Run: s.cfg.Run, Now: s.cfg.Now}
	res, err := sc.Scan(s.ctx, days, func(stage string, found int) {
		s.mu.Lock()
		if stage != "" {
			s.scan.Stage = stage
		}
		s.scan.Found = found
		s.mu.Unlock()
	})
	s.mu.Lock()
	defer s.mu.Unlock()
	s.scan.Finished = s.cfg.Now()
	if err != nil {
		s.scan.State, s.scan.Error = "error", err.Error()
		return
	}
	for _, it := range res.Items {
		s.registry[it.ID] = it
	}
	s.scan.State, s.scan.Stage, s.scan.Found = "done", "Concluído", len(res.Items)
	s.scan.Result = &res
}

func (s *Server) cleanStatus(w http.ResponseWriter, _ *http.Request) {
	s.mu.Lock()
	st := s.cleaning // Results só cresce por append: a cópia continua consistente
	s.mu.Unlock()
	st.Closing = s.ctx.Err() != nil
	writeJSON(w, http.StatusOK, st)
	if st.Closing && st.State == "done" {
		s.deliveredOnce.Do(func() { close(s.delivered) })
	}
}

// cleanStart valida o pedido e limpa em segundo plano: apagar muitos GB passa do
// tempo que os navegadores esperam por uma resposta.
func (s *Server) cleanStart(w http.ResponseWriter, r *http.Request) {
	var req struct {
		IDs []string `json:"ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.IDs) == 0 || len(req.IDs) > 500 {
		http.Error(w, "informe de 1 a 500 ids", http.StatusBadRequest)
		return
	}
	seen := map[string]bool{}
	var ids []string
	for _, id := range req.IDs {
		if !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	s.mu.Lock()
	if !s.begin() {
		s.mu.Unlock()
		http.Error(w, "já existe uma operação em andamento", http.StatusConflict)
		return
	}
	s.cleaning = cleanState{State: "running", Total: len(ids)}
	days := s.scan.Days
	s.mu.Unlock()

	go s.runClean(ids, days)
	writeJSON(w, http.StatusAccepted, map[string]string{"state": "running"})
}

func (s *Server) runClean(ids []string, days int) {
	defer s.jobs.Done()
	cl := &cleaner.Cleaner{Home: s.cfg.Home, Roots: s.cfg.Roots, Run: s.cfg.Run, Now: s.cfg.Now}
	before := s.cfg.Free()
	stopped := false
	for _, id := range ids {
		if s.ctx.Err() != nil {
			stopped = true
			break
		}
		s.mu.Lock()
		it, ok := s.registry[id]
		s.cleaning.Current = it.Name
		s.mu.Unlock()

		res := cleanResult{ID: id, Name: it.Name, Group: it.Group, Path: it.Path, Bytes: it.Bytes}
		if !ok {
			res.Error = "item desconhecido: faça um novo escaneamento"
		} else if err := cl.Remove(context.WithoutCancel(s.ctx), it, days); err != nil {
			var partial *model.PartialError
			res.Error, res.Partial = err.Error(), errors.As(err, &partial)
		}
		s.mu.Lock()
		s.cleaning.Results = append(s.cleaning.Results, res)
		if res.Error == "" {
			s.cleaning.Estimated += it.Bytes
		}
		if res.Error == "" || res.Partial { // o que foi mexido só volta à lista com novo escaneamento
			s.forget(id)
		}
		s.mu.Unlock()
	}
	var freed int64
	if after := s.cfg.Free(); after > before {
		freed = int64(after - before)
	}
	s.mu.Lock()
	s.cleaning.State, s.cleaning.Current = "done", ""
	s.cleaning.Freed, s.cleaning.Stopped = freed, stopped
	s.mu.Unlock()
}

// forget tira o item do registro e do resultado exibido. Deve ser chamado com s.mu
// travado. Cria um Result novo: o anterior pode estar sendo enviado a um navegador.
func (s *Server) forget(id string) {
	delete(s.registry, id)
	if s.scan.Result == nil {
		return
	}
	next := scanner.Result{Items: []model.Item{}, Notes: s.scan.Result.Notes}
	for _, it := range s.scan.Result.Items {
		if it.ID != id {
			next.Items = append(next.Items, it)
			next.Total += it.Bytes
		}
	}
	s.scan.Result = &next
}
