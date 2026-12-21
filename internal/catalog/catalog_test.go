package catalog

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/elencio-dev/project/internal/model"
)

func TestRulesAreSafeRelativePathsAndUnique(t *testing.T) {
	for _, goos := range []string{"linux", "darwin"} {
		t.Run(goos, func(t *testing.T) { checkRules(t, rulesFor(goos)) })
	}
}

func checkRules(t *testing.T, rules []Rule) {
	seen := map[string]bool{}
	for _, r := range rules {
		if r.Name == "" || r.Detail == "" || r.Hint == "" {
			t.Errorf("regra incompleta: %+v", r)
		}
		if filepath.IsAbs(r.Rel) || strings.Contains(r.Rel, "..") || filepath.Clean(r.Rel) != r.Rel {
			t.Errorf("caminho inseguro: %q", r.Rel)
		}
		if strings.Count(r.Rel, "/") == 0 {
			t.Errorf("regra %q aponta direto para uma pasta do HOME (muito ampla)", r.Rel)
		}
		if seen[r.Rel] {
			t.Errorf("regra duplicada: %q", r.Rel)
		}
		seen[r.Rel] = true
		if r.Risk != model.RiskSafe && r.Risk != model.RiskCaution {
			t.Errorf("risco inválido em %q", r.Rel)
		}
	}
}

func TestAbsAndID(t *testing.T) {
	r := Rules()[0]
	if got := r.Abs("/home/u"); got != "/home/u/"+r.Rel {
		t.Errorf("Abs = %q", got)
	}
	a, b := ID(model.KindCache, "/x"), ID(model.KindCache, "/x")
	if a != b || a == ID(model.KindProject, "/x") || a == ID(model.KindCache, "/y") {
		t.Error("ID deve ser estável e depender de tipo e caminho")
	}
}

func TestMacPathsReplaceLinuxOnes(t *testing.T) {
	linux := map[string]bool{}
	for _, r := range rulesFor("linux") {
		linux[r.Rel] = true
	}
	mac := map[string]bool{}
	for _, r := range rulesFor("darwin") {
		mac[r.Rel] = true
	}
	for from, to := range macPaths {
		if !linux[from] {
			t.Errorf("macPaths cita %q, que não existe no catálogo", from)
		}
		if mac[from] || !mac[to] {
			t.Errorf("no macOS esperava %q no lugar de %q", to, from)
		}
	}
}

func TestMavenRepositoryIsNeverOffered(t *testing.T) {
	for _, r := range Rules() {
		if strings.HasPrefix(r.Rel, ".m2") {
			t.Errorf("%q pode conter artefatos do `mvn install`, impossíveis de baixar de novo", r.Rel)
		}
	}
}
