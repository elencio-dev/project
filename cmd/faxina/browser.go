package main

import (
	"errors"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"syscall"
)

// browserEnv descreve o ambiente para escolher como abrir o navegador (injetável nos testes).
type browserEnv struct {
	goos     string
	wsl      bool
	lookPath func(string) (string, error)
}

func currentBrowserEnv() browserEnv {
	return browserEnv{goos: runtime.GOOS, wsl: isWSL(), lookPath: exec.LookPath}
}

// isWSL detecta o Windows Subsystem for Linux.
func isWSL() bool {
	if os.Getenv("WSL_DISTRO_NAME") != "" || os.Getenv("WSL_INTEROP") != "" {
		return true
	}
	b, err := os.ReadFile("/proc/sys/kernel/osrelease")
	return err == nil && strings.Contains(strings.ToLower(string(b)), "microsoft")
}

// browserCommand escolhe o programa que abre url no navegador padrão.
// No WSL prefere o navegador do Windows: wslview, depois rundll32.exe (explorer.exe
// não serve: com "?" na URL ele costuma não abrir nada).
func browserCommand(env browserEnv, url string) ([]string, error) {
	var candidates [][]string
	switch {
	case env.goos == "darwin":
		candidates = [][]string{{"open", url}}
	case env.wsl:
		candidates = [][]string{{"wslview", url}, {"rundll32.exe", "url.dll,FileProtocolHandler", url}, {"xdg-open", url}}
	default:
		candidates = [][]string{{"xdg-open", url}}
	}
	for _, c := range candidates {
		if p, err := env.lookPath(c[0]); err == nil {
			return append([]string{p}, c[1:]...), nil
		}
	}
	return nil, errors.New("nenhum programa para abrir o navegador foi encontrado")
}

// openBrowser abre url (que deve levar um ticket de uso único) sem esperar o navegador terminar; o código de saída é ignorado.
func openBrowser(url string) error {
	argv, err := browserCommand(currentBrowserEnv(), url)
	if err != nil {
		return err
	}
	cmd := exec.Command(argv[0], argv[1:]...)
	// Sessão própria: o Ctrl+C que encerra o Faxina não pode fechar o navegador do usuário.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if runtime.GOOS == "linux" && isWSL() {
		// Programas do Windows reclamam de pasta atual UNC (\\wsl.localhost\...).
		if _, err := os.Stat("/mnt/c"); err == nil {
			cmd.Dir = "/mnt/c"
		}
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}
