package scanner

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/elencio-dev/project/internal/model"
	"github.com/elencio-dev/project/internal/trash"
)

func fill(t *testing.T, p string, n int) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, make([]byte, n), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestScanCombinesSourcesAndSorts(t *testing.T) {
	home := t.TempDir()
	fill(t, filepath.Join(home, ".npm", "_cacache", "a"), 3<<20)
	fill(t, filepath.Join(home, ".gradle", "caches", "b"), 1<<20)
	fill(t, filepath.Join(home, "go", "pkg", "mod", "tiny"), 10) // abaixo do mínimo
	proj := filepath.Join(home, "work", "velho")
	fill(t, filepath.Join(proj, "package.json"), 2)
	fill(t, filepath.Join(proj, "package-lock.json"), 2)
	fill(t, filepath.Join(proj, "node_modules", "x", "big.bin"), 2<<20)
	old := time.Now().AddDate(0, 0, -100)
	_ = filepath.WalkDir(proj, func(p string, d os.DirEntry, err error) error { _ = os.Chtimes(p, old, old); return nil })

	s := &Scanner{Home: home, Roots: []string{home}}
	var stages []string
	res, err := s.Scan(context.Background(), 30, func(st string, _ int) {
		if st != "" {
			stages = append(stages, st)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Items) != 3 {
		t.Fatalf("esperava 3 itens, got %d: %+v", len(res.Items), res.Items)
	}
	for i := 1; i < len(res.Items); i++ {
		if res.Items[i-1].Bytes < res.Items[i].Bytes {
			t.Error("itens devem vir ordenados do maior para o menor")
		}
	}
	var sum int64
	kinds := map[model.Kind]int{}
	for _, it := range res.Items {
		sum += it.Bytes
		kinds[it.Kind]++
		if it.ID == "" {
			t.Error("item sem ID")
		}
	}
	if sum != res.Total || kinds[model.KindCache] != 2 || kinds[model.KindProject] != 1 {
		t.Errorf("total=%d sum=%d kinds=%v", res.Total, sum, kinds)
	}
	if len(stages) < 3 {
		t.Errorf("progresso insuficiente: %v", stages)
	}
	for _, it := range res.Items {
		if it.Kind == model.KindProject && it.Risk != model.RiskSafe {
			t.Error("projeto com lockfile deveria ser 'seguro'")
		}
	}
}

func TestScanCancelled(t *testing.T) {
	home := t.TempDir()
	fill(t, filepath.Join(home, ".npm", "_cacache", "a"), 1<<20)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := (&Scanner{Home: home, Roots: []string{home}}).Scan(ctx, 30, nil); err == nil {
		t.Error("devia retornar erro de contexto")
	}
}

func TestScanListsLeftoversOnce(t *testing.T) {
	home := t.TempDir()
	fill(t, filepath.Join(home, ".npm", trash.NewName(), "a"), 10)       // ao lado de um cache
	fill(t, filepath.Join(home, "go", "pkg", trash.NewName(), "a"), 10)  // achada pelas duas buscas
	fill(t, filepath.Join(home, "work", "app", trash.NewName(), "a"), 1) // num projeto
	res, err := (&Scanner{Home: home, Roots: []string{home}}).Scan(context.Background(), 30, nil)
	if err != nil || len(res.Items) != 3 {
		t.Fatalf("esperava 3 sobras, got %+v %v", res.Items, err)
	}
	for _, it := range res.Items {
		if it.Kind != model.KindLeftover {
			t.Errorf("tipo inesperado: %+v", it)
		}
	}
}
