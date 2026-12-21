package cleaner

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/elencio-dev/project/internal/model"
	"github.com/elencio-dev/project/internal/trash"
)

func mk(t *testing.T, p, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func setup(t *testing.T) (*Cleaner, string) {
	home := t.TempDir()
	return &Cleaner{Home: home, Roots: []string{home}, Now: time.Now}, home
}

func TestRemoveKnownCache(t *testing.T) {
	c, home := setup(t)
	p := filepath.Join(home, ".npm", "_cacache")
	mk(t, filepath.Join(p, "a", "b"), "x")
	if err := c.Remove(context.Background(), model.Item{Kind: model.KindCache, Path: p}, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(p); !os.IsNotExist(err) {
		t.Error("cache devia ter sido removido")
	}
}

func TestRemoveCacheHandlesReadOnlyTree(t *testing.T) {
	c, home := setup(t)
	p := filepath.Join(home, "go", "pkg", "mod")
	f := filepath.Join(p, "github.com", "x", "y@v1", "f.go")
	mk(t, f, "package y")
	_ = os.Chmod(f, 0o444)
	_ = os.Chmod(filepath.Dir(f), 0o555)
	if err := c.Remove(context.Background(), model.Item{Kind: model.KindCache, Path: p}, 0); err != nil {
		t.Fatalf("devia remover árvore somente-leitura: %v", err)
	}
}

func TestRefuseUnknownAndProtectedPaths(t *testing.T) {
	c, home := setup(t)
	mk(t, filepath.Join(home, "Documentos", "tese.docx"), "importante")
	for _, p := range []string{
		filepath.Join(home, "Documentos"), // existe, mas não é cache conhecido
		home,
		"/",
		"/etc",
		filepath.Join(home, ".npm", "_cacache", "..", "..", "Documentos"), // caminho não normalizado
		"relativo/caminho",
	} {
		if err := c.Remove(context.Background(), model.Item{Kind: model.KindCache, Path: p}, 0); err == nil {
			t.Errorf("%q devia ser recusado", p)
		}
	}
	if _, err := os.Stat(filepath.Join(home, "Documentos", "tese.docx")); err != nil {
		t.Fatal("arquivo do usuário foi apagado!")
	}
}

func TestRefuseSymlinkedCache(t *testing.T) {
	c, home := setup(t)
	target := t.TempDir()
	mk(t, filepath.Join(target, "dados"), "preciosos")
	if err := os.MkdirAll(filepath.Join(home, ".npm"), 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(home, ".npm", "_cacache")
	if err := os.Symlink(target, link); err != nil {
		t.Skip(err)
	}
	if err := c.Remove(context.Background(), model.Item{Kind: model.KindCache, Path: link}, 0); err == nil {
		t.Error("link simbólico devia ser recusado")
	}
	if _, err := os.Stat(filepath.Join(target, "dados")); err != nil {
		t.Fatal("o destino do link foi apagado!")
	}
}

func staleProject(t *testing.T, home string, days int) string {
	t.Helper()
	proj := filepath.Join(home, "work", "app")
	mk(t, filepath.Join(proj, "package.json"), "{}")
	mk(t, filepath.Join(proj, "node_modules", "x", "i.js"), "1")
	old := time.Now().AddDate(0, 0, -days)
	_ = filepath.WalkDir(proj, func(p string, d os.DirEntry, err error) error {
		_ = os.Chtimes(p, old, old)
		return nil
	})
	return filepath.Join(proj, "node_modules")
}

func TestRemoveStaleProjectArtifact(t *testing.T) {
	c, home := setup(t)
	p := staleProject(t, home, 90)
	if err := c.Remove(context.Background(), model.Item{Kind: model.KindProject, Path: p}, 30); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(p); !os.IsNotExist(err) {
		t.Error("node_modules devia ter sido removido")
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(p), "package.json")); err != nil {
		t.Error("package.json do projeto não pode ser tocado")
	}
}

func TestRefuseProjectWithRecentActivity(t *testing.T) {
	c, home := setup(t)
	p := staleProject(t, home, 90)
	mk(t, filepath.Join(filepath.Dir(p), "src.js"), "novo") // atividade recente após o scan
	if err := c.Remove(context.Background(), model.Item{Kind: model.KindProject, Path: p}, 30); err == nil {
		t.Error("projeto ativo devia ser recusado")
	}
	if _, err := os.Stat(p); err != nil {
		t.Error("nada devia ter sido apagado")
	}
}

func TestRefuseProjectOutsideRootsAndNonArtifacts(t *testing.T) {
	c, home := setup(t)
	outside := t.TempDir()
	mk(t, filepath.Join(outside, "package.json"), "{}")
	mk(t, filepath.Join(outside, "node_modules", "i"), "1")
	if err := c.Remove(context.Background(), model.Item{Kind: model.KindProject, Path: filepath.Join(outside, "node_modules")}, 0); err == nil {
		t.Error("fora das raízes devia ser recusado")
	}
	mk(t, filepath.Join(home, "w", "docs", "a.txt"), "x")
	if err := c.Remove(context.Background(), model.Item{Kind: model.KindProject, Path: filepath.Join(home, "w", "docs")}, 0); err == nil {
		t.Error("pasta qualquer devia ser recusada")
	}
}

func TestDockerKindUsesFixedActions(t *testing.T) {
	c, _ := setup(t)
	c.Run = func(context.Context, string, ...string) ([]byte, error) { return nil, nil }
	if err := c.Remove(context.Background(), model.Item{Kind: model.KindDocker, ID: "x"}, 0); err == nil {
		t.Error("id de docker desconhecido devia falhar")
	}
	if err := c.Remove(context.Background(), model.Item{Kind: "outro"}, 0); err == nil {
		t.Error("tipo desconhecido devia falhar")
	}
}

func TestRemoveLeftoverOnlyWithGeneratedName(t *testing.T) {
	c, home := setup(t)
	good := filepath.Join(home, "work", trash.NewName())
	besideCache := filepath.Join(home, ".npm", trash.NewName())
	mk(t, filepath.Join(good, "x"), "1")
	mk(t, filepath.Join(besideCache, "x"), "1")
	for _, p := range []string{good, besideCache} {
		if err := c.Remove(context.Background(), model.Item{Kind: model.KindLeftover, Path: p}, 0); err != nil {
			t.Error(err)
		}
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Errorf("%s devia ter sido removido", p)
		}
	}
	fake := filepath.Join(home, "work", ".faxina-lixo-minhas-fotos")
	outside := filepath.Join(t.TempDir(), trash.NewName())
	link := filepath.Join(home, "work", trash.NewName())
	mk(t, filepath.Join(fake, "foto.jpg"), "1")
	mk(t, filepath.Join(outside, "x"), "1")
	if err := os.Symlink(outside, link); err != nil {
		t.Skip(err)
	}
	for _, p := range []string{fake, outside, link} {
		if err := c.Remove(context.Background(), model.Item{Kind: model.KindLeftover, Path: p}, 0); err == nil {
			t.Errorf("%s devia ser recusado", p)
		}
	}
	for _, p := range []string{filepath.Join(fake, "foto.jpg"), filepath.Join(outside, "x")} {
		if _, err := os.Stat(p); err != nil {
			t.Errorf("%s foi apagado!", p)
		}
	}
}

func TestFailureBeforeStartingTouchesNothing(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignora permissões")
	}
	c, home := setup(t)
	p := staleProject(t, home, 90)
	parent := filepath.Dir(p)
	if err := os.Chmod(parent, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(parent, 0o755) })
	err := c.Remove(context.Background(), model.Item{Kind: model.KindProject, Path: p}, 30)
	var partial *model.PartialError
	if err == nil || errors.As(err, &partial) {
		t.Errorf("esperava erro sem remoção parcial, got %v", err)
	}
	if _, err := os.Stat(filepath.Join(p, "x", "i.js")); err != nil {
		t.Error("o conteúdo não podia ter sido tocado")
	}
}
