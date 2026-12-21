// Package server expõe a interface web local do Faxina.
//
// Modelo de ameaça: o servidor roda no seu computador e APAGA arquivos. Outra
// página aberta no navegador (ou um site malicioso) não pode acioná-lo. Por isso:
//   - escuta só em loopback e confere o cabeçalho Host (contra DNS rebinding);
//   - exige um token aleatório impresso no terminal, trocado por um cookie
//     HttpOnly + SameSite=Strict;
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
	busy     bool // limpando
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
	ctx, cancel := context.WithCancel(context.Background())
	return &Server{cfg: cfg, token: randHex(24), session: randHex(24), csrf: randHex(24), index: t,
		ctx: ctx, cancel: cancel, hosts: map[string]bool{}, registry: map[string]model.Item{},
		scan: scanState{State: "idle", Days: 30}}, nil
}

// Token é o segredo da URL de acesso.
func (s *Server) Token() string { return s.token }

// Close cancela varreduras em andamento.
func (s *Server) Close() { s.cancel() }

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
	mux.HandleFunc("POST /api/clean", s.authed(s.csrfOnly(s.clean)))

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
		if !eq(t, s.token) {
			http.Error(w, "token inválido", http.StatusUnauthorized)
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
	if s.scan.State == "running" || s.busy {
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

type cleanResult struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Freed int64  `json:"freed"`
	Error string `json:"error,omitempty"`
}

func (s *Server) clean(w http.ResponseWriter, r *http.Request) {
	var req struct {
		IDs []string `json:"ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.IDs) == 0 || len(req.IDs) > 500 {
		http.Error(w, "informe de 1 a 500 ids", http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	if s.scan.State == "running" || s.busy {
		s.mu.Unlock()
		http.Error(w, "já existe uma operação em andamento", http.StatusConflict)
		return
	}
	s.busy = true
	days := s.scan.Days
	s.mu.Unlock()
	defer func() { s.mu.Lock(); s.busy = false; s.mu.Unlock() }()

	cl := &cleaner.Cleaner{Home: s.cfg.Home, Roots: s.cfg.Roots, Run: s.cfg.Run, Now: s.cfg.Now}
	var results []cleanResult
	var freed int64
	seen := map[string]bool{}
	for _, id := range req.IDs {
		if seen[id] {
			continue
		}
		seen[id] = true
		s.mu.Lock()
		it, ok := s.registry[id]
		s.mu.Unlock()
		if !ok {
			results = append(results, cleanResult{ID: id, Error: "item desconhecido: faça um novo escaneamento"})
			continue
		}
		if err := cl.Remove(s.ctx, it, days); err != nil {
			results = append(results, cleanResult{ID: id, Name: it.Name, Error: err.Error()})
			continue
		}
		freed += it.Bytes
		results = append(results, cleanResult{ID: id, Name: it.Name, Freed: it.Bytes})
		s.forget(id)
	}
	writeJSON(w, http.StatusOK, map[string]any{"results": results, "freed": freed, "disks": s.cfg.Disks()})
}

// forget remove o item do registro e do resultado exibido.
func (s *Server) forget(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.registry, id)
	if s.scan.Result == nil {
		return
	}
	keep := s.scan.Result.Items[:0:0]
	var total int64
	for _, it := range s.scan.Result.Items {
		if it.ID != id {
			keep = append(keep, it)
			total += it.Bytes
		}
	}
	s.scan.Result.Items, s.scan.Result.Total = keep, total
}
