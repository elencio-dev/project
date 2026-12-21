package trash

import "testing"

func TestNames(t *testing.T) {
	a, b := NewName(), NewName()
	if a == b || !Is(a) || !Is(b) {
		t.Errorf("nomes inválidos: %q %q", a, b)
	}
	for _, n := range []string{"", ".faxina-lixo-", ".faxina-lixo-importante", "x" + a, a + "x", "node_modules"} {
		if Is(n) {
			t.Errorf("%q não devia ser reconhecido", n)
		}
	}
}
