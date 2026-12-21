// Package projects encontra artefatos regeneráveis (node_modules, target, .venv)
// de projetos que não recebem atividade há dias.
//
// Um diretório só é candidato se estiver ao lado do arquivo que prova de onde
// ele veio (package.json, Cargo.toml, pyvenv.cfg...). Isso evita apagar uma
// pasta chamada "target" que não seja de build.
package projects

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/elencio-dev/project/internal/trash"
)

// Candidate é um artefato regenerável encontrado.
type Candidate struct {
	Path     string // caminho absoluto do artefato
	Project  string // diretório do projeto dono
	Name     string // node_modules | target | .venv | venv
	Lock     bool   // existe lockfile: a recriação traz as mesmas versões
	Last     time.Time
	Leftover bool // sobra de uma limpeza interrompida; não depende de inatividade
}

// AgeDays devolve os dias sem atividade em relação a now.
func (c Candidate) AgeDays(now time.Time) int {
	if c.Last.IsZero() || now.Before(c.Last) {
		return 0
	}
	return int(now.Sub(c.Last).Hours() / 24)
}

// lockFiles só tem arquivos que fixam versões exatas. pyproject.toml,
// requirements.txt e pom.xml ficam de fora: aceitam intervalos de versões.
var lockFiles = map[string][]string{
	"node_modules": {"package-lock.json", "npm-shrinkwrap.json", "yarn.lock", "pnpm-lock.yaml", "bun.lock", "bun.lockb"},
	"target":       {"Cargo.lock"},
	".venv":        {"uv.lock", "poetry.lock", "pdm.lock", "Pipfile.lock"},
	"venv":         {"uv.lock", "poetry.lock", "pdm.lock", "Pipfile.lock"},
}

// ErrNotArtifact indica que o caminho não é um artefato reconhecido.
var ErrNotArtifact = errors.New("não é um artefato de projeto reconhecido")

func exists(p string) bool { _, err := os.Lstat(p); return err == nil }

// Classify decide se path é um artefato regenerável e devolve seus metadados.
func Classify(path string) (Candidate, error) {
	name := filepath.Base(path)
	parent := filepath.Dir(path)
	info, err := os.Lstat(path)
	if err != nil || !info.IsDir() { // link simbólico (não é dir para Lstat) também cai aqui
		return Candidate{}, ErrNotArtifact
	}
	ok := false
	switch name {
	case "node_modules":
		ok = exists(filepath.Join(parent, "package.json"))
	case "target":
		ok = exists(filepath.Join(parent, "Cargo.toml")) || exists(filepath.Join(parent, "pom.xml"))
	case ".venv", "venv":
		ok = exists(filepath.Join(path, "pyvenv.cfg"))
	}
	if !ok {
		return Candidate{}, ErrNotArtifact
	}
	repo := repoRoot(parent)
	return Candidate{Path: path, Project: parent, Name: name,
		Lock: hasLock(parent, repo, name), Last: lastActivity(parent, repo)}, nil
}

// repoRoot devolve a pasta mais próxima, a partir de dir, que contém .git, ou "".
// Um .git no próprio HOME (dotfiles) é ignorado: senão todo projeto pareceria ativo.
func repoRoot(dir string) string {
	home, _ := os.UserHomeDir()
	for d := dir; ; d = filepath.Dir(d) {
		if exists(filepath.Join(d, ".git")) && d != filepath.Clean(home) {
			return d
		}
		if d == filepath.Dir(d) {
			return ""
		}
	}
}

// hasLock procura o lockfile no projeto e, em monorepos, nas pastas acima até a raiz do repositório.
func hasLock(project, repo, artifact string) bool {
	for d := project; ; d = filepath.Dir(d) {
		for _, l := range lockFiles[artifact] {
			if exists(filepath.Join(d, l)) {
				return true
			}
		}
		if repo == "" || d == repo || d == filepath.Dir(d) {
			return false
		}
	}
}

// maxActivityEntries limita quantos arquivos do projeto são consultados.
const maxActivityEntries = 20000

// lastActivity é a modificação mais recente entre os arquivos do projeto (sem
// contar artefatos e pastas ocultas) e o git do repositório a que ele pertence.
func lastActivity(project, repo string) time.Time {
	var newest time.Time
	bump := func(fi fs.FileInfo, err error) {
		if err == nil && fi.ModTime().After(newest) {
			newest = fi.ModTime()
		}
	}
	// Primeiro os filhos diretos: contam sempre, mesmo que o projeto passe do limite abaixo.
	entries, _ := os.ReadDir(project)
	for _, e := range entries {
		if !ignoredForActivity(e.Name()) {
			bump(e.Info())
		}
	}
	seen := 0
	_ = filepath.WalkDir(project, func(p string, d fs.DirEntry, err error) error {
		if err != nil || p == project {
			return nil
		}
		if seen++; seen > maxActivityEntries {
			return filepath.SkipAll
		}
		if d.IsDir() && (ignoredForActivity(d.Name()) || strings.HasPrefix(d.Name(), ".")) {
			return filepath.SkipDir
		}
		bump(d.Info())
		return nil
	})
	if repo != "" {
		git := gitDir(repo)
		for _, f := range []string{"index", "HEAD", "logs/HEAD"} {
			bump(os.Lstat(filepath.Join(git, filepath.FromSlash(f))))
		}
	}
	return newest
}

func ignoredForActivity(name string) bool {
	return isArtifactName(name) || trash.Is(name) || name == ".git"
}

// gitDir resolve o .git de repo, que é um arquivo "gitdir: ..." em worktrees e submódulos.
func gitDir(repo string) string {
	p := filepath.Join(repo, ".git")
	b, err := os.ReadFile(p)
	if err != nil {
		return p // diretório normal
	}
	dir, ok := strings.CutPrefix(strings.TrimSpace(string(b)), "gitdir: ")
	if !ok {
		return p
	}
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(repo, dir)
	}
	return dir
}

// skipDirs são pastas de ferramentas que nunca são percorridas, em qualquer nível.
var skipDirs = map[string]bool{
	".git": true, ".cache": true, ".npm": true, ".nvm": true, ".cargo": true, ".rustup": true,
	".vscode-server": true, ".claude": true, ".local": true, ".gradle": true, ".m2": true,
	".docker": true, ".bun": true, ".pico-sdk": true, "Trash": true,
}

// systemDirs só são ignoradas neste caminho exato: ~/dev é uma pasta comum de projetos.
var systemDirs = map[string]bool{"/proc": true, "/sys": true, "/dev": true, "/run": true, "/mnt": true, "/snap": true}

const maxDepth = 8

// Scan percorre roots e devolve os artefatos com pelo menos minDays sem atividade.
func Scan(ctx context.Context, roots []string, minDays int, now time.Time) ([]Candidate, error) {
	var out []Candidate
	seen := map[string]bool{}
	home, _ := os.UserHomeDir()
	snapData := filepath.Join(home, "snap") // dados de aplicativos, não projetos
	for _, root := range roots {
		root = filepath.Clean(root)
		err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if cerr := ctx.Err(); cerr != nil {
				return cerr
			}
			if err != nil || !d.IsDir() { // links simbólicos não são seguidos
				return nil
			}
			if p == root {
				return nil
			}
			name := d.Name()
			if depth(root, p) > maxDepth || skipDirs[name] || systemDirs[p] || p == snapData {
				return filepath.SkipDir
			}
			if trash.Is(name) {
				if !seen[p] {
					seen[p] = true
					out = append(out, Candidate{Path: p, Project: filepath.Dir(p), Name: name, Leftover: true})
				}
				return filepath.SkipDir
			}
			if isArtifactName(name) {
				if c, cerr := Classify(p); cerr == nil && !seen[c.Path] {
					seen[c.Path] = true
					if c.AgeDays(now) >= minDays {
						out = append(out, c)
					}
				}
				return filepath.SkipDir // nunca entra dentro de node_modules/target/venv
			}
			if strings.HasPrefix(name, ".") {
				return filepath.SkipDir
			}
			return nil
		})
		if err != nil && ctx.Err() != nil {
			return out, err
		}
	}
	return out, nil
}

func isArtifactName(n string) bool {
	return n == "node_modules" || n == "target" || n == ".venv" || n == "venv"
}

func depth(root, p string) int {
	rel, err := filepath.Rel(root, p)
	if err != nil {
		return 0
	}
	return strings.Count(rel, string(filepath.Separator)) + 1
}
