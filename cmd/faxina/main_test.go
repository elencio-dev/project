package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestRoots(t *testing.T) {
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	a, b := filepath.Join(home, "a"), filepath.Join(home, "b")
	for _, d := range []string{a, b} {
		if err := os.Mkdir(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	link := filepath.Join(home, "atalho")
	if err := os.Symlink(b, link); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "arquivo"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(home)
	for in, want := range map[string][]string{
		"":                   {home},
		" " + a + "/ , ,~/b": {a, b},
		"a":                  {a}, // relativo
		link:                 {b}, // link simbólico
		"~":                  {home},
	} {
		if got, err := roots(in, home); err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("%q: %v %v, queria %v", in, got, err, want)
		}
	}
	for _, in := range []string{"~/nao-existe", a + ",/nao/existe", "arquivo", ","} {
		if got, err := roots(in, home); err == nil {
			t.Errorf("%q devia falhar, got %v", in, got)
		}
	}
}

func TestServeRefusesNonLoopback(t *testing.T) {
	for _, addr := range []string{"0.0.0.0:0", "192.168.1.10:8080", "example.com:80"} {
		if err := serve([]string{"--addr", addr}); err == nil {
			t.Errorf("%s devia ser recusado", addr)
		}
	}
	if err := serve([]string{"--addr", "sem-porta"}); err == nil {
		t.Error("endereço inválido devia falhar")
	}
}

func TestUnknownCommand(t *testing.T) {
	if err := run([]string{"apagar-tudo"}); err == nil {
		t.Error("comando desconhecido devia falhar")
	}
}
