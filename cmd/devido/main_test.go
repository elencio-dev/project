package main

import "testing"

func TestParseRateBP(t *testing.T) {
	for in, want := range map[string]int{"2.65": 265, "0": 0, "4": 400, "3.005": 301} {
		got, err := parseRateBP(in)
		if err != nil || got != want {
			t.Errorf("%q: got %d, %v; want %d", in, got, err, want)
		}
	}
	for _, in := range []string{"", "abc", "-1", "51"} {
		if _, err := parseRateBP(in); err == nil {
			t.Errorf("%q devia falhar", in)
		}
	}
}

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
