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
	"github.com/elencio-dev/project/internal/trash"
)

// Cleaner executa remoções seguras.
type Cleaner struct {
	Home  string
	Roots []string
	Run   dockerinfo.Runner
	Now   func() time.Time
}

// Remove apaga o item. minDays é o limite de inatividade usado no scan (projetos).
// Um *model.PartialError indica que algo já foi apagado; nos demais erros nada foi tocado.
func (c *Cleaner) Remove(ctx context.Context, it model.Item, minDays int) error {
	switch it.Kind {
	case model.KindCache:
		return c.removeCache(it.Path)
	case model.KindProject:
		return c.removeProject(it.Path, minDays)
	case model.KindLeftover:
		return c.removeLeftover(it.Path)
	case model.KindDocker:
		return dockerinfo.Run(ctx, c.Run, it)
	}
	return errors.New("tipo de item desconhecido")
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

// insideRoots diz se p está dentro (e não é) de alguma das pastas escaneadas.
func (c *Cleaner) insideRoots(p string) bool {
	for _, r := range c.Roots {
		if rel, err := filepath.Rel(filepath.Clean(r), p); err == nil && rel != "." && filepath.IsLocal(rel) {
			return true
		}
	}
	return false
}

func (c *Cleaner) removeCache(p string) error {
	if err := c.guard(p); err != nil {
		return err
	}
	for _, r := range catalog.Rules() {
		if r.Abs(c.Home) == p {
			return removeTree(p)
		}
	}
	return errors.New("este cache não está na lista de caches conhecidos")
}

func (c *Cleaner) removeProject(p string, minDays int) error {
	if err := c.guard(p); err != nil {
		return err
	}
	if !c.insideRoots(p) {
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

// removeLeftover termina uma limpeza interrompida: só aceita nomes gerados pelo próprio Faxina,
// dentro das pastas escaneadas ou ao lado de um cache conhecido.
func (c *Cleaner) removeLeftover(p string) error {
	if err := c.guard(p); err != nil {
		return err
	}
	if !trash.Is(filepath.Base(p)) {
		return errors.New("não é uma sobra de limpeza do Faxina")
	}
	known := c.insideRoots(p)
	for _, r := range catalog.Rules() {
		known = known || filepath.Dir(r.Abs(c.Home)) == filepath.Dir(p)
	}
	if !known {
		return errors.New("fora das pastas conhecidas")
	}
	if ok, err := checkDir(p); !ok {
		return err
	}
	return purge(p)
}

// checkDir confirma que p é um diretório de verdade. Devolve false e nil se p já não existe.
func checkDir(p string) (bool, error) {
	fi, err := os.Lstat(p)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil // objetivo cumprido
	}
	if err != nil {
		return false, err
	}
	if !fi.IsDir() { // para Lstat, um link simbólico também não é diretório
		return false, errors.New("é um link simbólico ou não é um diretório")
	}
	return true, nil
}

// removeTree tira p do lugar de uma vez (rename) e só depois apaga o conteúdo. Se o
// rename falhar, nada foi tocado; se a remoção parar no meio, o projeto fica sem a
// pasta, e não com uma pasta quebrada, e a sobra aparece no próximo escaneamento.
func removeTree(p string) error {
	if ok, err := checkDir(p); !ok {
		return err
	}
	tmp := filepath.Join(filepath.Dir(p), trash.NewName())
	if err := os.Rename(p, tmp); err != nil {
		return fmt.Errorf("nada foi apagado: %w", err)
	}
	return purge(tmp)
}

// purge apaga a árvore, tornando graváveis os diretórios somente-leitura (como go/pkg/mod).
func purge(p string) error {
	_ = filepath.WalkDir(p, func(q string, d fs.DirEntry, err error) error {
		if err == nil && d.IsDir() {
			_ = os.Chmod(q, 0o700)
		}
		return nil
	})
	if err := os.RemoveAll(p); err != nil {
		return &model.PartialError{Msg: fmt.Sprintf("apagado em parte; sobrou %s (%v). Escaneie de novo para tentar o resto", p, err)}
	}
	return nil
}
