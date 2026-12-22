// Package scanner reúne caches conhecidos, artefatos de projetos parados e Docker.
package scanner

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"github.com/elencio-dev/project/internal/catalog"
	"github.com/elencio-dev/project/internal/dockerinfo"
	"github.com/elencio-dev/project/internal/model"
	"github.com/elencio-dev/project/internal/projects"
	"github.com/elencio-dev/project/internal/sizer"
	"github.com/elencio-dev/project/internal/trash"
)

// minBytes descarta itens pequenos demais para valer o ruído (256 KiB).
const minBytes = 256 << 10

// Scanner coleta os itens limpáveis.
type Scanner struct {
	Home  string
	Roots []string
	Run   dockerinfo.Runner
	Now   func() time.Time
}

// Result é o resultado de uma varredura.
type Result struct {
	Items []model.Item `json:"items"`
	Notes []string     `json:"notes"`
	Total int64        `json:"total"`
}

// Progress recebe o estágio atual e quantos itens já foram achados.
type Progress func(stage string, found int)

// Scan procura itens; days é a inatividade mínima de projetos.
func (s *Scanner) Scan(ctx context.Context, days int, progress Progress) (Result, error) {
	if progress == nil {
		progress = func(string, int) {}
	}
	now := time.Now
	if s.Now != nil {
		now = s.Now
	}
	var res Result
	var mu sync.Mutex
	add := func(it model.Item) {
		mu.Lock()
		res.Items = append(res.Items, it)
		n := len(res.Items)
		mu.Unlock()
		progress("", n)
	}

	// 1) caches conhecidos
	progress("Medindo caches de ferramentas…", 0)
	var jobs []func()
	for _, r := range catalog.Rules() {
		r := r
		p := r.Abs(s.Home)
		if fi, err := os.Lstat(p); err != nil || !fi.IsDir() {
			continue
		}
		jobs = append(jobs, func() {
			b, err := sizer.Size(ctx, p)
			if err != nil || b < minBytes {
				return
			}
			add(model.Item{ID: catalog.ID(model.KindCache, p), Kind: model.KindCache, Name: r.Name, Path: p,
				Detail: r.Detail, Hint: r.Hint, Bytes: b, Risk: r.Risk})
		})
	}
	runPool(ctx, jobs, 4)
	if err := ctx.Err(); err != nil {
		return res, err
	}

	// 2) projetos parados
	progress("Procurando projetos parados…", len(res.Items))
	cands, err := projects.Scan(ctx, s.Roots, days, now())
	if err != nil {
		return res, err
	}
	cands = append(cands, s.cacheLeftovers(cands)...)
	progress("Medindo projetos parados…", len(res.Items))
	jobs = nil
	for _, c := range cands {
		c := c
		jobs = append(jobs, func() {
			b, err := sizer.Size(ctx, c.Path)
			if err != nil {
				return
			}
			if c.Leftover {
				add(leftoverItem(c, b))
				return
			}
			if b < minBytes {
				return
			}
			add(projectItem(c, b, now()))
		})
	}
	runPool(ctx, jobs, 4)
	if err := ctx.Err(); err != nil {
		return res, err
	}

	// 3) Docker
	if s.Run != nil {
		progress("Consultando o Docker…", len(res.Items))
		items, note := dockerinfo.Scan(ctx, s.Run)
		for _, it := range items {
			add(it)
		}
		if note != "" {
			res.Notes = append(res.Notes, note)
		}
	}

	sort.Slice(res.Items, func(i, j int) bool { return res.Items[i].Bytes > res.Items[j].Bytes })
	for _, it := range res.Items {
		res.Total += it.Bytes
	}
	return res, nil
}

// cacheLeftovers acha sobras de limpezas interrompidas ao lado dos caches conhecidos,
// em pastas que a busca de projetos não percorre.
func (s *Scanner) cacheLeftovers(found []projects.Candidate) []projects.Candidate {
	seen := map[string]bool{}
	for _, c := range found {
		seen[c.Path] = true
	}
	var out []projects.Candidate
	for _, r := range catalog.Rules() {
		dir := filepath.Dir(r.Abs(s.Home))
		entries, _ := os.ReadDir(dir)
		for _, e := range entries {
			p := filepath.Join(dir, e.Name())
			if e.IsDir() && trash.Is(e.Name()) && !seen[p] {
				seen[p] = true
				out = append(out, projects.Candidate{Path: p, Project: dir, Name: e.Name(), Leftover: true})
			}
		}
	}
	return out
}

func leftoverItem(c projects.Candidate, bytes int64) model.Item {
	return model.Item{ID: catalog.ID(model.KindLeftover, c.Path), Kind: model.KindLeftover,
		Name: "Sobra de limpeza interrompida", Path: c.Path, Group: filepath.Base(c.Project),
		Detail: "O Faxina começou a apagar esta pasta e não terminou.",
		Hint:   "não é preciso; o conteúdo original já tinha sido confirmado para remoção.",
		Bytes:  bytes, Risk: model.RiskSafe}
}

func projectItem(c projects.Candidate, bytes int64, now time.Time) model.Item {
	risk := model.RiskSafe
	if !c.Lock {
		risk = model.RiskCaution
	}
	hint := map[string]string{
		"node_modules": "Rode `npm ci` (ou pnpm/yarn install) dentro do projeto.",
		"target":       "Rode `cargo build` (ou mvn package) dentro do projeto.",
		".venv":        "Recrie o ambiente (`python -m venv`) e reinstale as dependências.",
		"venv":         "Recrie o ambiente (`python -m venv`) e reinstale as dependências.",
	}[c.Name]
	if !c.Lock {
		hint += " Sem lockfile: as versões reinstaladas podem diferir."
	}
	return model.Item{ID: catalog.ID(model.KindProject, c.Path), Kind: model.KindProject,
		Name: c.Name, Path: c.Path, Group: filepath.Base(c.Project),
		Detail: fmt.Sprintf("Projeto %s, sem atividade há %d dias.", c.Project, c.AgeDays(now)),
		Hint:   hint, Bytes: bytes, Risk: risk, AgeDays: c.AgeDays(now)}
}

func runPool(ctx context.Context, jobs []func(), workers int) {
	ch := make(chan func())
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range ch {
				if ctx.Err() == nil {
					j()
				}
			}
		}()
	}
	for _, j := range jobs {
		ch <- j
	}
	close(ch)
	wg.Wait()
}
