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
)

// Candidate é um artefato regenerável encontrado.
type Candidate struct {
	Path    string // caminho absoluto do artefato
	Project string // diretório do projeto dono
	Name    string // node_modules | target | .venv | venv
	Lock    bool   // existe lockfile/requirements: a recriação é reproduzível
	Last    time.Time
}

// AgeDays devolve os dias sem atividade em relação a now.
func (c Candidate) AgeDays(now time.Time) int {
	if c.Last.IsZero() || now.Before(c.Last) {
		return 0
	}
	return int(now.Sub(c.Last).Hours() / 24)
}

var activityMarkers = []string{
	"package.json", "package-lock.json", "yarn.lock", "pnpm-lock.yaml", "bun.lockb",
	"Cargo.toml", "Cargo.lock", "pom.xml", "pyproject.toml", "requirements.txt",
	".git/index", ".git/HEAD", ".git/logs/HEAD",
}

var lockFiles = map[string][]string{
	"node_modules": {"package-lock.json", "yarn.lock", "pnpm-lock.yaml", "bun.lockb"},
	"target":       {"Cargo.lock", "pom.xml"},
	".venv":        {"requirements.txt", "pyproject.toml", "uv.lock", "poetry.lock"},
	"venv":         {"requirements.txt", "pyproject.toml", "uv.lock", "poetry.lock"},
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
	c := Candidate{Path: path, Project: parent, Name: name, Last: lastActivity(parent, name)}
	for _, l := range lockFiles[name] {
		if exists(filepath.Join(parent, l)) {
			c.Lock = true
			break
		}
	}
	return c, nil
}

// lastActivity é a modificação mais recente entre marcadores do projeto, git
// e os filhos diretos da pasta (exceto o próprio artefato).
func lastActivity(project, artifact string) time.Time {
	var newest time.Time
	bump := func(p string) {
		if fi, err := os.Lstat(p); err == nil && fi.ModTime().After(newest) {
			newest = fi.ModTime()
		}
	}
	for _, m := range activityMarkers {
		bump(filepath.Join(project, filepath.FromSlash(m)))
	}
	if entries, err := os.ReadDir(project); err == nil {
		for _, e := range entries {
			if e.Name() == artifact {
				continue
			}
			bump(filepath.Join(project, e.Name()))
		}
	}
	return newest
}

// skipDirs nunca são percorridos (grandes, de sistema ou de ferramentas).
var skipDirs = map[string]bool{
	"proc": true, "sys": true, "dev": true, "mnt": true, "snap": true,
	".git": true, ".cache": true, ".npm": true, ".nvm": true, ".cargo": true, ".rustup": true,
	".vscode-server": true, ".claude": true, ".local": true, ".gradle": true, ".m2": true,
	".docker": true, ".bun": true, ".pico-sdk": true, "Trash": true,
}

const maxDepth = 8

// Scan percorre roots e devolve os artefatos com pelo menos minDays sem atividade.
func Scan(ctx context.Context, roots []string, minDays int, now time.Time) ([]Candidate, error) {
	var out []Candidate
	seen := map[string]bool{}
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
			if depth(root, p) > maxDepth || (skipDirs[name] && !isArtifactName(name)) {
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
			if strings.HasPrefix(name, ".") && name != ".venv" {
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
