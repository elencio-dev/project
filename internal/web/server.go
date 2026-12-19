// Package web contém o servidor HTTP: rotas, segurança e renderização.
package web

import (
	"context"
	"crypto/subtle"
	"embed"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"path"
	"strings"
	"sync"
	"time"

	"github.com/elencio-dev/project/internal/store"
)

//go:embed templates/*.html
var templateFS embed.FS

//go:embed static
var staticFS embed.FS

const (
	cookieName   = "devido_session"
	maxBodyBytes = 64 << 10
)

// Config reúne as opções do servidor.
type Config struct {
	ReferenceRateBP   int           // taxa de referência do BCE em pontos-base
	AllowRegistration bool          // permite criar contas novas
	SecureCookies     bool          // marca o cookie como Secure e envia HSTS (usar com HTTPS)
	BcryptCost        int           // 0 = custo por omissão (12)
	SessionTTL        time.Duration // 0 = 14 dias
	TrustedOrigins    []string      // origens extra aceites em POSTs (ex.: https://app.exemplo.pt)
	ClientIPHeader    string        // cabeçalho do proxy com o IP real (ex.: Fly-Client-IP); vazio = RemoteAddr
	Now               func() time.Time
	Logger            *slog.Logger
}

// Server é o handler HTTP da aplicação.
type Server struct {
	st      *store.Store
	cfg     Config
	pages   map[string]*template.Template
	handler http.Handler
	limiter *rateLimiter
	dummy   []byte // hash falso para igualar o tempo de login de utilizadores inexistentes
}

// New cria o servidor.
func New(st *store.Store, cfg Config) (*Server, error) {
	if cfg.BcryptCost == 0 {
		cfg.BcryptCost = 12
	}
	if cfg.SessionTTL == 0 {
		cfg.SessionTTL = 14 * 24 * time.Hour
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.Logger == nil {
		cfg.Logger = slog.Default()
	}
	s := &Server{st: st, cfg: cfg, limiter: newRateLimiter(10, time.Minute), pages: map[string]*template.Template{}}

	base, err := template.ParseFS(templateFS, "templates/base.html")
	if err != nil {
		return nil, err
	}
	entries, err := fs.ReadDir(templateFS, "templates")
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		if e.Name() == "base.html" {
			continue
		}
		clone, err := base.Clone()
		if err != nil {
			return nil, err
		}
		t, err := clone.ParseFS(templateFS, "templates/"+e.Name())
		if err != nil {
			return nil, err
		}
		s.pages[e.Name()] = t
	}
	s.dummy, err = hashPassword("senha-falsa-para-igualar-tempo", cfg.BcryptCost)
	if err != nil {
		return nil, err
	}

	mux := http.NewServeMux()
	sub, _ := fs.Sub(staticFS, "static")
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(sub))))
	mux.HandleFunc("GET /healthz", s.healthz)
	mux.HandleFunc("GET /{$}", s.home)
	mux.HandleFunc("GET /register", s.registerForm)
	mux.HandleFunc("POST /register", s.registerSubmit)
	mux.HandleFunc("GET /login", s.loginForm)
	mux.HandleFunc("POST /login", s.loginSubmit)
	mux.HandleFunc("POST /logout", s.auth(s.logout))
	mux.HandleFunc("GET /invoices", s.auth(s.dashboard))
	mux.HandleFunc("GET /invoices/new", s.auth(s.invoiceForm))
	mux.HandleFunc("POST /invoices/new", s.auth(s.invoiceCreate))
	mux.HandleFunc("POST /invoices/demo", s.auth(s.invoiceDemo))
	mux.HandleFunc("POST /invoices/{id}/paid", s.auth(s.invoicePaid))
	mux.HandleFunc("POST /invoices/{id}/delete", s.auth(s.invoiceDelete))
	mux.HandleFunc("GET /invoices/{id}/letter", s.auth(s.letter))

	cop := http.NewCrossOriginProtection()
	for _, o := range cfg.TrustedOrigins {
		if err := cop.AddTrustedOrigin(o); err != nil {
			return nil, fmt.Errorf("origem confiável inválida %q: %w", o, err)
		}
	}
	cop.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.cfg.Logger.Warn("pedido cross-origin recusado", "origin", r.Header.Get("Origin"), "host", r.Host, "sec_fetch_site", r.Header.Get("Sec-Fetch-Site"))
		http.Error(w, fmt.Sprintf("Origem não permitida (Origin=%q, Host=%q). Se acede por outro endereço, defina DEVIDO_ALLOWED_ORIGINS.", r.Header.Get("Origin"), r.Host), http.StatusForbidden)
	}))
	s.handler = s.logRequests(s.secure(cop.Handler(http.MaxBytesHandler(mux, maxBodyBytes))))
	return s, nil
}

// Handler devolve o http.Handler pronto a servir.
func (s *Server) Handler() http.Handler { return s.handler }

// ---------- middleware ----------

type statusWriter struct {
	http.ResponseWriter
	code int
}

func (w *statusWriter) WriteHeader(c int) { w.code = c; w.ResponseWriter.WriteHeader(c) }

func (s *Server) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sw := &statusWriter{ResponseWriter: w, code: 200}
		start := time.Now()
		next.ServeHTTP(sw, r)
		// só método, caminho e estado: sem query string nem dados pessoais
		s.cfg.Logger.Info("request", "method", r.Method, "path", r.URL.Path, "status", sw.code, "ms", time.Since(start).Milliseconds())
	})
}

func (s *Server) secure(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		if s.cfg.SecureCookies {
			h.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		if path.Dir(r.URL.Path) != "/static" {
			h.Set("Cache-Control", "no-store")
		}
		next.ServeHTTP(w, r)
	})
}

// auth exige sessão válida e, nos pedidos POST, um token CSRF correto.
func (s *Server) auth(next func(http.ResponseWriter, *http.Request, *store.Session)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sess := s.session(r)
		if sess == nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		if r.Method == http.MethodPost {
			if err := r.ParseForm(); err != nil {
				http.Error(w, "pedido inválido", http.StatusBadRequest)
				return
			}
			if subtle.ConstantTimeCompare([]byte(r.PostFormValue("csrf")), []byte(sess.CSRF)) != 1 {
				http.Error(w, "token CSRF inválido", http.StatusForbidden)
				return
			}
		}
		next(w, r, sess)
	}
}

func (s *Server) session(r *http.Request) *store.Session {
	c, err := r.Cookie(cookieName)
	if err != nil || c.Value == "" {
		return nil
	}
	sess, err := s.st.SessionByToken(r.Context(), c.Value)
	if err != nil {
		return nil
	}
	return sess
}

func (s *Server) setSessionCookie(w http.ResponseWriter, token string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name: cookieName, Value: token, Path: "/", MaxAge: maxAge,
		HttpOnly: true, Secure: s.cfg.SecureCookies, SameSite: http.SameSiteLaxMode,
	})
}

// ---------- limitador de tentativas ----------

type rateLimiter struct {
	mu     sync.Mutex
	max    int
	window time.Duration
	hits   map[string][]time.Time
}

func newRateLimiter(max int, window time.Duration) *rateLimiter {
	return &rateLimiter{max: max, window: window, hits: map[string][]time.Time{}}
}

// allow regista uma tentativa e diz se ainda está dentro do limite.
func (l *rateLimiter) allow(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	cut := now.Add(-l.window)
	kept := l.hits[key][:0]
	for _, t := range l.hits[key] {
		if t.After(cut) {
			kept = append(kept, t)
		}
	}
	if len(kept) >= l.max {
		l.hits[key] = kept
		return false
	}
	l.hits[key] = append(kept, now)
	if len(l.hits) > 10000 { // evita crescimento ilimitado
		for k, v := range l.hits {
			if len(v) == 0 || !v[len(v)-1].After(cut) {
				delete(l.hits, k)
			}
		}
	}
	return true
}

// clientIP devolve o IP do cliente. O cabeçalho configurado só deve ser usado
// quando o servidor está atrás de um proxy que o define (e sobrescreve o valor do cliente).
func (s *Server) clientIP(r *http.Request) string {
	if h := s.cfg.ClientIPHeader; h != "" {
		if v := strings.TrimSpace(strings.Split(r.Header.Get(h), ",")[0]); net.ParseIP(v) != nil {
			return v
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// ---------- renderização ----------

type page struct {
	Title  string
	Active string
	User   *store.User
	CSRF   string
	Error  string
	Flash  string
	Data   any
}

func (s *Server) render(w http.ResponseWriter, name string, status int, p page) {
	t, ok := s.pages[name]
	if !ok {
		http.Error(w, "página inexistente", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := t.ExecuteTemplate(w, "base", p); err != nil {
		s.cfg.Logger.Error("render", "page", name, "err", err)
	}
}

func (s *Server) serverError(w http.ResponseWriter, err error) {
	s.cfg.Logger.Error("erro interno", "err", err)
	http.Error(w, "erro interno", http.StatusInternalServerError)
}

func (s *Server) healthz(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.st.Ping(ctx); err != nil && !errors.Is(err, context.Canceled) {
		http.Error(w, "db indisponível", http.StatusServiceUnavailable)
		return
	}
	w.Write([]byte("ok"))
}
