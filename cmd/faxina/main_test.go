package main

import (
	"reflect"
	"testing"
)

func TestRoots(t *testing.T) {
	if got := roots("", "/home/u"); !reflect.DeepEqual(got, []string{"/home/u"}) {
		t.Errorf("padrão: %v", got)
	}
	if got := roots(" /a/b/ , ,/c", "/home/u"); !reflect.DeepEqual(got, []string{"/a/b", "/c"}) {
		t.Errorf("lista: %v", got)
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
