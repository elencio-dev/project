// Comando devido: servidor web para cobrança de faturas em atraso.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/elencio-dev/project/internal/store"
	"github.com/elencio-dev/project/internal/web"
)

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func envBool(key string, def bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return def
	}
	return b
}

// parseRateBP converte "2.65" (percentagem) em pontos-base (265).
func parseRateBP(s string) (int, error) {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || f < 0 || f > 50 {
		return 0, fmt.Errorf("taxa inválida %q (use percentagem entre 0 e 50, ex.: 2.65)", s)
	}
	return int(f*100 + 0.5), nil
}

func main() {
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	if err := run(log); err != nil {
		log.Error("falha", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	rate, err := parseRateBP(env("DEVIDO_REFERENCE_RATE", "2.65"))
	if err != nil {
		return err
	}
	if os.Getenv("DEVIDO_REFERENCE_RATE") == "" {
		log.Warn("DEVIDO_REFERENCE_RATE não definida: a usar 2.65%. Defina a taxa do BCE em vigor a 1 jan/1 jul do semestre.")
	}
	st, err := store.Open(env("DEVIDO_DB", "devido.db"))
	if err != nil {
		return err
	}
	defer st.Close()

	srv, err := web.New(st, web.Config{
		ReferenceRateBP:   rate,
		AllowRegistration: envBool("DEVIDO_ALLOW_REGISTRATION", true),
		SecureCookies:     envBool("DEVIDO_SECURE_COOKIES", true),
		Logger:            log,
	})
	if err != nil {
		return err
	}
	if envBool("DEVIDO_SECURE_COOKIES", true) {
		log.Info("cookies Secure ativos: use HTTPS (ou DEVIDO_SECURE_COOKIES=false só em desenvolvimento local)")
	}

	httpSrv := &http.Server{
		Addr:              env("DEVIDO_ADDR", "127.0.0.1:8080"),
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		t := time.NewTicker(time.Hour)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				_ = st.PurgeExpiredSessions(ctx)
			}
		}
	}()
	errc := make(chan error, 1)
	go func() {
		log.Info("a escutar", "addr", httpSrv.Addr)
		errc <- httpSrv.ListenAndServe()
	}()
	select {
	case err := <-errc:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return httpSrv.Shutdown(shutdown)
	}
	return nil
}
