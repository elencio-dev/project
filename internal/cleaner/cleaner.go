// Package cleaner remove itens encontrados pelo scanner, revalidando tudo antes.
//
// Princípio: o servidor só recebe IDs; aqui o caminho é conferido de novo contra
// a lista de regras conhecidas (caches) ou contra as provas do projeto (artefatos).
// Qualquer dúvida vira erro e nada é apagado.
package cleaner

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/elencio-dev/project/internal/catalog"
	"github.com/elencio-dev/project/internal/dockerinfo"
	"github.com/elencio-dev/project/internal/model"
	"github.com/elencio-dev/project/internal/projects"
)

// Cleaner executa remoções seguras.
type Cleaner struct {
	Home  string
	Roots []string
	Run   dockerinfo.Runner
	Now   func() time.Time
}

// Remove apaga o item. minDays é o limite de inatividade usado no scan (projetos).
func (c *Cleaner) Remove(ctx context.Context, it model.Item, minDays int) error {
	switch it.Kind {
	case model.KindCache:
		return c.removeCache(it.Path)
	case model.KindProject:
		return c.removeProject(it.Path, minDays)
	case model.KindDocker:
		return dockerinfo.Run(ctx, c.Run, it.ID)
	}
	return fmt.Errorf("tipo de item desconhecido")
}

func (c *Cleaner) guard(p string) error {
	if !filepath.IsAbs(p) || filepath.Clean(p) != p {
		return errors.New("caminho inválido")
	}
	if p == "/" || p == filepath.Clean(c.Home) || len(strings.Split(strings.Trim(p, "/"), "/")) < 3 {
		return errors.New("caminho protegido")
	}
	return nil
}

func (c *Cleaner) removeCache(p string) error {
	if err := c.guard(p); err != nil {
		return err
	}
	known := false
	for _, r := range catalog.Rules() {
		if r.Abs(c.Home) == p {
			known = true
			break
		}
	}
	if !known {
		return errors.New("este cache não está na lista de caches conhecidos")
	}
	return removeTree(p)
}

func (c *Cleaner) removeProject(p string, minDays int) error {
	if err := c.guard(p); err != nil {
		return err
	}
	inside := false
	for _, r := range c.Roots {
		if rel, err := filepath.Rel(filepath.Clean(r), p); err == nil && rel != "." && !strings.HasPrefix(rel, "..") {
			inside = true
		}
	}
	if !inside {
		return errors.New("fora das pastas de projetos escaneadas")
	}
	cand, err := projects.Classify(p)
	if err != nil {
		return err
	}
	now := time.Now
	if c.Now != nil {
		now = c.Now
	}
	if cand.AgeDays(now()) < minDays {
		return errors.New("o projeto teve atividade recente; nada foi apagado")
	}
	return removeTree(p)
}

// removeTree apaga a árvore; recusa links simbólicos na raiz e torna diretórios
// somente-leitura (como go/pkg/mod) graváveis antes de remover.
func removeTree(p string) error {
	fi, err := os.Lstat(p)
	if errors.Is(err, fs.ErrNotExist) {
		return nil // já não existe: objetivo cumprido
	}
	if err != nil {
		return err
	}
	if fi.Mode()&os.ModeSymlink != 0 || !fi.IsDir() {
		return errors.New("é um link simbólico ou não é um diretório")
	}
	_ = filepath.WalkDir(p, func(q string, d fs.DirEntry, err error) error {
		if err == nil && d.IsDir() {
			_ = os.Chmod(q, 0o700)
		}
		return nil
	})
	return os.RemoveAll(p)
}
