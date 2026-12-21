// Package dockerinfo lê o uso de disco do Docker e executa um conjunto FIXO de limpezas.
//
// Nenhum argumento vem do usuário: cada ação é uma linha de comando literal.
// Volumes nunca são oferecidos para limpeza (podem conter dados de bancos).
package dockerinfo

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/elencio-dev/project/internal/catalog"
	"github.com/elencio-dev/project/internal/humanize"
	"github.com/elencio-dev/project/internal/model"
)

// Runner executa um comando externo (substituível nos testes).
type Runner func(ctx context.Context, name string, args ...string) ([]byte, error)

// ExecRunner roda o comando de verdade, com limite de tempo.
func ExecRunner(ctx context.Context, name string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	return exec.CommandContext(ctx, name, args...).CombinedOutput()
}

type action struct {
	id, name, detail, hint string
	risk                   model.Risk
	argv                   []string
}

var actions = map[string]action{
	"Build Cache": {"docker:builder", "Build cache do Docker", "Camadas de build intermediárias (docker builder prune).",
		"As próximas builds serão mais lentas.", model.RiskSafe, []string{"builder", "prune", "-f"}},
	"Containers": {"docker:containers", "Containers parados do Docker", "Containers que não estão rodando (docker container prune). Os dados gravados dentro deles somem.",
		"Recrie com docker run/compose.", model.RiskCaution, []string{"container", "prune", "-f"}},
	"Images": {"docker:images", "Imagens do Docker sem uso", "Imagens que nenhum container usa (docker image prune -a). A estimativa inclui imagens com tag.",
		"Imagens de registro voltam com docker pull; imagens construídas só localmente precisam ser reconstruídas.", model.RiskCaution, []string{"image", "prune", "-a", "-f"}},
}

type dfRow struct {
	Type        string `json:"Type"`
	Reclaimable string `json:"Reclaimable"`
}

// Scan devolve os itens limpáveis e uma nota (por exemplo, sobre volumes).
func Scan(ctx context.Context, run Runner) ([]model.Item, string) {
	out, err := run(ctx, "docker", "system", "df", "--format", "{{json .}}")
	if err != nil {
		return nil, "Docker indisponível ou sem permissão; essa parte foi ignorada."
	}
	var items []model.Item
	note := ""
	sc := bufio.NewScanner(bytes.NewReader(out))
	for sc.Scan() {
		var r dfRow
		if json.Unmarshal(sc.Bytes(), &r) != nil {
			continue
		}
		if r.Type == "Local Volumes" {
			if b := ParseSize(r.Reclaimable); b > 0 {
				note = fmt.Sprintf("Volumes do Docker têm cerca de %s sem uso, mas o Faxina não os apaga: podem guardar dados de bancos. Revise com `docker volume ls`.", humanize.Bytes(b))
			}
			continue
		}
		a, ok := actions[r.Type]
		if !ok {
			continue
		}
		if b := ParseSize(r.Reclaimable); b > 0 {
			items = append(items, model.Item{ID: catalog.ID(model.KindDocker, a.id), Kind: model.KindDocker, Name: a.name,
				Detail: a.detail, Hint: a.hint, Bytes: b, Risk: a.risk})
		}
	}
	return items, note
}

// ActionFor devolve os argumentos fixos associados a um item do Docker.
func ActionFor(id string) ([]string, bool) {
	for _, a := range actions {
		if catalog.ID(model.KindDocker, a.id) == id {
			return a.argv, true
		}
	}
	return nil, false
}

// Run executa a limpeza do item (somente comandos da lista fixa).
func Run(ctx context.Context, run Runner, id string) error {
	argv, ok := ActionFor(id)
	if !ok {
		return fmt.Errorf("ação do Docker desconhecida")
	}
	out, err := run(ctx, "docker", argv...)
	if err != nil {
		return fmt.Errorf("docker %s falhou: %s", strings.Join(argv, " "), strings.TrimSpace(string(out)))
	}
	return nil
}

// ParseSize converte "19.8GB (71%)" ou "1.5kB" em bytes (unidades decimais do Docker).
func ParseSize(s string) int64 {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, ' '); i >= 0 {
		s = s[:i]
	}
	units := []struct {
		suf string
		mul float64
	}{{"TB", 1e12}, {"GB", 1e9}, {"MB", 1e6}, {"kB", 1e3}, {"KB", 1e3}, {"B", 1}}
	for _, u := range units {
		if strings.HasSuffix(s, u.suf) {
			f, err := strconv.ParseFloat(strings.TrimSuffix(s, u.suf), 64)
			if err != nil || f < 0 {
				return 0
			}
			return int64(f * u.mul)
		}
	}
	return 0
}
