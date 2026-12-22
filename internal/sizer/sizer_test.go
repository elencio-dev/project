package sizer

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func write(t *testing.T, p string, n int) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, make([]byte, n), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestSizeCountsAllocatedBlocks(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "a.bin"), 1<<20)
	write(t, filepath.Join(dir, "sub", "b.bin"), 1<<20)
	got, err := Size(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	if got < 2<<20 || got > 3<<20 {
		t.Errorf("tamanho %d fora do esperado (~2 MiB)", got)
	}
}

func TestSizeCountsHardlinkOnce(t *testing.T) {
	dir := t.TempDir()
	orig := filepath.Join(dir, "big.bin")
	write(t, orig, 1<<20)
	one, _ := Size(context.Background(), dir)
	for i := 0; i < 5; i++ {
		if err := os.Link(orig, filepath.Join(dir, "link"+string(rune('a'+i)))); err != nil {
			t.Skipf("hardlinks indisponíveis: %v", err)
		}
	}
	many, _ := Size(context.Background(), dir)
	if many > one+64<<10 { // só as entradas de diretório podem crescer
		t.Errorf("hardlinks contados em dobro: %d vs %d", many, one)
	}
}

func TestSizeIgnoresFilesStillLinkedElsewhere(t *testing.T) {
	store, dir := t.TempDir(), t.TempDir()
	write(t, filepath.Join(store, "big.bin"), 1<<20)
	if err := os.Link(filepath.Join(store, "big.bin"), filepath.Join(dir, "big.bin")); err != nil {
		t.Skipf("hardlinks indisponíveis: %v", err)
	}
	if got, _ := Size(context.Background(), dir); got > 64<<10 {
		t.Errorf("apagar um hardlink não libera o arquivo: %d", got)
	}
}

func TestSizeDoesNotFollowSymlinks(t *testing.T) {
	outside := t.TempDir()
	write(t, filepath.Join(outside, "huge.bin"), 4<<20)
	dir := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(dir, "link")); err != nil {
		t.Skip(err)
	}
	got, _ := Size(context.Background(), dir)
	if got > 1<<20 {
		t.Errorf("seguiu o link simbólico: %d", got)
	}
}

func TestSizeStopsOnCancel(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "a"), 10)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Size(ctx, dir); err == nil {
		t.Error("contexto cancelado devia interromper a medição")
	}
}

func TestSizeMissingPathIsZero(t *testing.T) {
	got, err := Size(context.Background(), filepath.Join(t.TempDir(), "nao-existe"))
	if err != nil || got != 0 {
		t.Errorf("got %d, %v", got, err)
	}
}
