package main

import "testing"

func TestTrustedOrigins(t *testing.T) {
	got := trustedOrigins("127.0.0.1:8080", " https://a.example , ,https://b.example")
	want := map[string]bool{"https://a.example": true, "https://b.example": true, "http://localhost:8080": true, "http://127.0.0.1:8080": true, "http://[::1]:8080": true}
	if len(got) != len(want) {
		t.Fatalf("got %v", got)
	}
	for _, o := range got {
		if !want[o] {
			t.Errorf("origem inesperada %q", o)
		}
	}
	if g := trustedOrigins("10.0.0.5:8080", ""); len(g) != 0 {
		t.Errorf("endereço não-loopback não devia gerar origens: %v", g)
	}
}
