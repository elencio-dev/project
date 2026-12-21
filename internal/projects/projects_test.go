package projects

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func mk(t *testing.T, p string, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func age(t *testing.T, dir string, days int) {
	t.Helper()
	old := time.Now().AddDate(0, 0, -days)
	_ = filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err == nil {
			_ = os.Chtimes(p, old, old)
		}
		return nil
	})
}

func TestClassifyRequiresProofFile(t *testing.T) {
	root := t.TempDir()
	mk(t, filepath.Join(root, "a", "package.json"), "{}")
	mk(t, filepath.Join(root, "a", "node_modules", "x", "i.js"), "1")
	mk(t, filepath.Join(root, "b", "node_modules", "x", "i.js"), "1") // sem package.json
	mk(t, filepath.Join(root, "c", "target", "f"), "1")               // sem Cargo.toml
	mk(t, filepath.Join(root, "d", "Cargo.toml"), "")
	mk(t, filepath.Join(root, "d", "target", "f"), "1")
	mk(t, filepath.Join(root, "e", ".venv", "pyvenv.cfg"), "")
	for path, want := range map[string]bool{
		filepath.Join(root, "a", "node_modules"): true,
		filepath.Join(root, "b", "node_modules"): false,
		filepath.Join(root, "c", "target"):       false,
		filepath.Join(root, "d", "target"):       true,
		filepath.Join(root, "e", ".venv"):        true,
		filepath.Join(root, "a"):                 false,
	} {
		_, err := Classify(path)
		if (err == nil) != want {
			t.Errorf("%s: err=%v, want ok=%v", path, err, want)
		}
	}
}

func TestClassifyRejectsSymlink(t *testing.T) {
	root := t.TempDir()
	mk(t, filepath.Join(root, "p", "package.json"), "{}")
	real := filepath.Join(root, "real")
	if err := os.MkdirAll(real, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(real, filepath.Join(root, "p", "node_modules")); err != nil {
		t.Skip(err)
	}
	if _, err := Classify(filepath.Join(root, "p", "node_modules")); err == nil {
		t.Error("link simbólico não pode ser aceito como artefato")
	}
}

func TestLockDetection(t *testing.T) {
	root := t.TempDir()
	mk(t, filepath.Join(root, "a", "package.json"), "{}")
	mk(t, filepath.Join(root, "a", "package-lock.json"), "{}")
	mk(t, filepath.Join(root, "a", "node_modules", "i"), "1")
	mk(t, filepath.Join(root, "b", "package.json"), "{}")
	mk(t, filepath.Join(root, "b", "node_modules", "i"), "1")
	a, _ := Classify(filepath.Join(root, "a", "node_modules"))
	b, _ := Classify(filepath.Join(root, "b", "node_modules"))
	if !a.Lock || b.Lock {
		t.Errorf("lock a=%v b=%v", a.Lock, b.Lock)
	}
}

func TestScanFindsOnlyStaleProjects(t *testing.T) {
	root := t.TempDir()
	mk(t, filepath.Join(root, "velho", "package.json"), "{}")
	mk(t, filepath.Join(root, "velho", "node_modules", "x", "i.js"), "1")
	mk(t, filepath.Join(root, "ativo", "package.json"), "{}")
	mk(t, filepath.Join(root, "ativo", "node_modules", "x", "i.js"), "1")
	mk(t, filepath.Join(root, "velho", "node_modules", "x", "node_modules", "y", "package.json"), "{}") // aninhado
	age(t, filepath.Join(root, "velho"), 90)
	got, err := Scan(context.Background(), []string{root}, 30, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || filepath.Base(got[0].Project) != "velho" {
		t.Fatalf("esperava só 'velho', got %+v", got)
	}
	if d := got[0].AgeDays(time.Now()); d < 89 {
		t.Errorf("idade %d, esperava ~90", d)
	}
}

func TestScanSkipsHiddenAndToolDirs(t *testing.T) {
	root := t.TempDir()
	mk(t, filepath.Join(root, ".cache", "p", "package.json"), "{}")
	mk(t, filepath.Join(root, ".cache", "p", "node_modules", "i"), "1")
	age(t, root, 90)
	got, _ := Scan(context.Background(), []string{root}, 1, time.Now())
	if len(got) != 0 {
		t.Errorf("não devia entrar em diretórios ocultos: %+v", got)
	}
}

func TestScanCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Scan(ctx, []string{t.TempDir()}, 1, time.Now()); err == nil {
		t.Error("devia respeitar o cancelamento")
	}
}
