// Package catalog lista caches de ferramentas de desenvolvimento conhecidos.
//
// O repositório do Maven (~/.m2/repository) fica de fora de propósito: ele mistura
// downloads com artefatos do `mvn install`, que nenhum servidor devolve.
//
// Só entram diretórios que a própria ferramenta recria sozinha. Nada aqui é
// calculado a partir de entrada do usuário: o Faxina nunca apaga um caminho
// que não esteja nesta lista (ou que o pacote projects tenha validado).
package catalog

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"runtime"

	"github.com/elencio-dev/project/internal/model"
)

// Rule descreve um cache conhecido, com caminho relativo ao HOME.
type Rule struct {
	Name   string
	Rel    string // relativo ao HOME
	Detail string
	Hint   string
	Risk   model.Risk
}

// macPaths traz os caminhos que mudam no macOS; os demais são iguais aos do Linux.
var macPaths = map[string]string{
	".cache/pip":              "Library/Caches/pip",
	".cache/go-build":         "Library/Caches/go-build",
	".cache/ms-playwright":    "Library/Caches/ms-playwright",
	".cache/trivy":            "Library/Caches/trivy",
	".cache/typescript":       "Library/Caches/typescript",
	".cache/vscode-cpptools":  "Library/Caches/vscode-cpptools",
	".cache/dotslash":         "Library/Caches/dotslash",
	".cache/yarn":             "Library/Caches/Yarn",
	".local/share/pnpm/store": "Library/pnpm/store",
}

// Rules devolve as regras embutidas para o sistema atual.
func Rules() []Rule { return rulesFor(runtime.GOOS) }

func rulesFor(goos string) []Rule {
	rules := []Rule{
		{"Cache do npm", ".npm/_cacache", "Pacotes baixados pelo npm.", "O npm baixa de novo quando precisar.", model.RiskSafe},
		{"Cache do npx", ".npm/_npx", "Pacotes temporários executados com npx.", "O npx baixa de novo ao rodar.", model.RiskSafe},
		{"Cache do pip", ".cache/pip", "Wheels e pacotes Python baixados.", "O pip baixa de novo ao instalar.", model.RiskSafe},
		{"Build cache do Go", ".cache/go-build", "Objetos compilados pelo go build.", "A próxima compilação será mais lenta.", model.RiskSafe},
		{"Navegadores do Playwright", ".cache/ms-playwright", "Chromium, Firefox e WebKit do Playwright.", "Rode `npx playwright install`.", model.RiskCaution},
		{"Chromium do Puppeteer", ".cache/puppeteer", "Navegadores baixados pelo Puppeteer.", "O Puppeteer baixa de novo.", model.RiskCaution},
		{"Banco de vulnerabilidades do Trivy", ".cache/trivy", "Bases de dados do scanner Trivy.", "O Trivy baixa a base na próxima execução.", model.RiskCaution},
		{"Cache do TypeScript", ".cache/typescript", "Tipos e metadados do editor.", "Regenera ao abrir projetos.", model.RiskSafe},
		{"Ferramentas C++ do VS Code", ".cache/vscode-cpptools", "Índice de IntelliSense do C/C++.", "Regenera ao abrir projetos C/C++.", model.RiskSafe},
		{"Cache do dotslash", ".cache/dotslash", "Binários baixados pelo dotslash.", "Baixados de novo quando usados.", model.RiskCaution},
		{"Cache do Yarn", ".cache/yarn", "Pacotes baixados pelo Yarn.", "O Yarn baixa de novo.", model.RiskSafe},
		{"Cache do Bun", ".bun/install/cache", "Pacotes baixados pelo Bun.", "O Bun baixa de novo.", model.RiskSafe},
		{"Store do pnpm", ".local/share/pnpm/store", "Pacotes compartilhados do pnpm.", "O pnpm baixa de novo; projetos usam hardlinks para ele.", model.RiskCaution},
		{"Cache de módulos do Go", "go/pkg/mod", "Dependências Go baixadas.", "Precisa de rede na próxima compilação.", model.RiskCaution},
		{"Cache do Gradle", ".gradle/caches", "Dependências e artefatos do Gradle.", "Precisa de rede e a primeira build será lenta.", model.RiskCaution},
		{"Registro do Cargo", ".cargo/registry", "Crates baixados pelo Cargo.", "Precisa de rede na próxima build.", model.RiskCaution},
	}
	if goos == "darwin" {
		for i, r := range rules {
			if p, ok := macPaths[r.Rel]; ok {
				rules[i].Rel = p
			}
		}
	}
	return rules
}

// Abs devolve o caminho absoluto da regra para um HOME.
func (r Rule) Abs(home string) string { return filepath.Join(home, filepath.FromSlash(r.Rel)) }

// ID gera um identificador estável (kind+caminho) para o item.
func ID(kind model.Kind, path string) string {
	h := sha256.Sum256([]byte(string(kind) + "\x00" + path))
	return hex.EncodeToString(h[:6])
}
