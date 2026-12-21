// Comando faxina: encontra e libera espaço de caches e artefatos de desenvolvimento.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"text/tabwriter"
	"time"

	"github.com/elencio-dev/project/internal/dockerinfo"
	"github.com/elencio-dev/project/internal/humanize"
	"github.com/elencio-dev/project/internal/scanner"
	"github.com/elencio-dev/project/internal/server"
)

const usage = `Faxina — libere espaço em disco de caches e projetos parados.

Uso:
  faxina [serve] [--addr 127.0.0.1:0] [--roots DIR,DIR]   abre a interface web local
  faxina scan    [--days 30] [--roots DIR,DIR] [--json]   lista o que pode ser liberado (não apaga nada)

O Faxina só apaga pela interface web, depois de você marcar os itens e confirmar.`

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "faxina:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	cmd := "serve"
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		cmd, args = args[0], args[1:]
	}
	switch cmd {
	case "serve":
		return serve(args)
	case "scan":
		return scan(args)
	case "help":
		fmt.Println(usage)
		return nil
	}
	return fmt.Errorf("comando desconhecido %q\n\n%s", cmd, usage)
}

func roots(flagVal, home string) []string {
	if flagVal == "" {
		return []string{home}
	}
	var out []string
	for _, r := range strings.Split(flagVal, ",") {
		if r = strings.TrimSpace(r); r != "" {
			out = append(out, filepath.Clean(r))
		}
	}
	return out
}

func scan(args []string) error {
	fs := flag.NewFlagSet("scan", flag.ContinueOnError)
	days := fs.Int("days", 30, "dias sem atividade para considerar um projeto parado")
	rootsFlag := fs.String("roots", "", "pastas de projetos (padrão: HOME)")
	asJSON := fs.Bool("json", false, "saída em JSON")
	if err := fs.Parse(args); err != nil {
		return err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	sc := &scanner.Scanner{Home: home, Roots: roots(*rootsFlag, home), Run: dockerinfo.ExecRunner}
	res, err := sc.Scan(ctx, *days, func(stage string, _ int) {
		if stage != "" && !*asJSON {
			fmt.Fprintln(os.Stderr, "…", stage)
		}
	})
	if err != nil {
		return err
	}
	if *asJSON {
		return json.NewEncoder(os.Stdout).Encode(res)
	}
	tw := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "TAMANHO\tRISCO\tITEM\tCAMINHO")
	for _, it := range res.Items {
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", humanize.Bytes(it.Bytes), it.Risk, it.Name, it.Path)
	}
	_ = tw.Flush()
	for _, n := range res.Notes {
		fmt.Println("\nNota:", n)
	}
	fmt.Printf("\nTotal liberável: %s em %d itens. Use `faxina` para apagar com segurança.\n", humanize.Bytes(res.Total), len(res.Items))
	return nil
}

func serve(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	addr := fs.String("addr", "127.0.0.1:0", "endereço de escuta (somente loopback)")
	rootsFlag := fs.String("roots", "", "pastas de projetos (padrão: HOME)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	host, _, err := net.SplitHostPort(*addr)
	if err != nil {
		return fmt.Errorf("--addr inválido: %w", err)
	}
	if ip := net.ParseIP(host); host != "localhost" && (ip == nil || !ip.IsLoopback()) {
		return errors.New("por segurança o Faxina só escuta em loopback (127.0.0.1, ::1 ou localhost)")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	srv, err := server.New(server.Config{Home: home, Roots: roots(*rootsFlag, home), Run: dockerinfo.ExecRunner})
	if err != nil {
		return err
	}
	defer srv.Close()
	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		return err
	}
	_, port, _ := net.SplitHostPort(ln.Addr().String())
	for _, h := range []string{"127.0.0.1", "localhost", "[::1]"} {
		srv.AllowHost(net.JoinHostPort(strings.Trim(h, "[]"), port))
	}
	fmt.Printf("Faxina rodando. Abra no navegador:\n\n  http://127.0.0.1:%s/?t=%s\n\nCtrl+C para encerrar.\n", port, srv.Token())

	hs := &http.Server{Handler: srv.Handler(), ReadHeaderTimeout: 5 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		sh, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = hs.Shutdown(sh)
	}()
	if err := hs.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
