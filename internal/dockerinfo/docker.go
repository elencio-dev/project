// Package dockerinfo lê o uso de disco do Docker e executa um conjunto FIXO de limpezas.
//
// O usuário não fornece argumentos. Containers e imagens são removidos um a um, pelos
// IDs que o próprio Docker informou no escaneamento e que continuam na mesma situação
// na hora de apagar: nunca com `prune`, que levaria também o que parou depois.
// Volumes nunca são oferecidos para limpeza (podem conter dados de bancos).
package dockerinfo

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/elencio-dev/project/internal/catalog"
	"github.com/elencio-dev/project/internal/humanize"
	"github.com/elencio-dev/project/internal/model"
)

// Runner executa um comando externo (substituível nos testes).
type Runner func(ctx context.Context, name string, args ...string) ([]byte, error)

// ExecRunner roda o comando de verdade, com limite de tempo e em grupo de processos
// próprio: um Ctrl+C no terminal não interrompe a remoção em andamento.
func ExecRunner(ctx context.Context, name string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	return cmd.CombinedOutput()
}

type action struct {
	id, name, detail, hint string
	risk                   model.Risk
	// list devolve o que pode ser removido agora; nil para o build cache.
	list func(context.Context, Runner) ([]model.Ref, error)
	// remove é o comando que recebe as referências (ou o comando completo, sem list).
	remove []string
	byName bool // remove pelo nome (imagens com tag) em vez do ID
}

var actions = map[string]action{
	"Build Cache": {id: "docker:builder", name: "Build cache do Docker", detail: "Camadas de build intermediárias (docker builder prune).",
		hint: "As próximas builds serão mais lentas.", risk: model.RiskSafe, remove: []string{"builder", "prune", "-f"}},
	"Containers": {id: "docker:containers", name: "Containers parados do Docker", detail: "Containers que não estavam rodando no escaneamento. Os dados gravados dentro deles somem.",
		hint: "Recrie com docker run/compose.", risk: model.RiskCaution, list: stoppedContainers, remove: []string{"container", "rm"}},
	"Images": {id: "docker:images", name: "Imagens do Docker sem uso", detail: "Imagens que nenhum container usava no escaneamento, inclusive as com tag.",
		hint: "Imagens de registro voltam com docker pull; imagens construídas só localmente precisam ser reconstruídas.", risk: model.RiskCaution, list: unusedImages, remove: []string{"image", "rm"}, byName: true},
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
		b := ParseSize(r.Reclaimable)
		if b <= 0 {
			continue
		}
		if r.Type == "Local Volumes" {
			note = fmt.Sprintf("Volumes do Docker têm cerca de %s sem uso, mas o Faxina não os apaga: podem guardar dados de bancos. Revise com `docker volume ls`.", humanize.Bytes(b))
			continue
		}
		a, ok := actions[r.Type]
		if !ok {
			continue
		}
		it := model.Item{ID: catalog.ID(model.KindDocker, a.id), Kind: model.KindDocker, Name: a.name,
			Detail: a.detail, Hint: a.hint, Bytes: b, Risk: a.risk}
		if a.list != nil {
			refs, err := a.list(ctx, run)
			if err != nil || len(refs) == 0 {
				continue // sem saber exatamente o que seria apagado, não oferece
			}
			it.Refs = refs
			for _, ref := range refs {
				it.Contents = append(it.Contents, ref.Name)
			}
		}
		items = append(items, it)
	}
	return items, note
}

// lines roda o comando e devolve as linhas não vazias, separadas em n campos por tabulação.
func lines(ctx context.Context, run Runner, n int, args ...string) ([][]string, error) {
	out, err := run(ctx, "docker", args...)
	if err != nil {
		return nil, err
	}
	var rows [][]string
	for _, l := range strings.Split(string(out), "\n") {
		if l = strings.TrimSpace(l); l == "" {
			continue
		}
		f := strings.Split(l, "\t")
		if len(f) != n {
			return nil, fmt.Errorf("saída inesperada do docker: %q", l)
		}
		rows = append(rows, f)
	}
	return rows, nil
}

func stoppedContainers(ctx context.Context, run Runner) ([]model.Ref, error) {
	rows, err := lines(ctx, run, 3, "container", "ls", "-a", "--no-trunc", "--format", "{{.ID}}\t{{.State}}\t{{.Names}}")
	if err != nil {
		return nil, err
	}
	var refs []model.Ref
	for _, r := range rows {
		switch r[1] {
		case "exited", "created", "dead":
			refs = append(refs, model.Ref{ID: r[0], Name: r[2]})
		}
	}
	return refs, nil
}

func unusedImages(ctx context.Context, run Runner) ([]model.Ref, error) {
	containers, err := lines(ctx, run, 1, "container", "ls", "-a", "--no-trunc", "--format", "{{.ID}}")
	if err != nil {
		return nil, err
	}
	used := map[string]bool{}
	if len(containers) > 0 {
		args := []string{"container", "inspect", "--format", "{{.Image}}"}
		for _, c := range containers {
			args = append(args, c[0])
		}
		images, err := lines(ctx, run, 1, args...)
		if err != nil {
			return nil, err
		}
		for _, i := range images {
			used[i[0]] = true
		}
	}
	rows, err := lines(ctx, run, 3, "image", "ls", "--no-trunc", "--format", "{{.ID}}\t{{.Repository}}\t{{.Tag}}")
	if err != nil {
		return nil, err
	}
	var refs []model.Ref
	for _, r := range rows {
		if used[r[0]] {
			continue
		}
		name := r[1] + ":" + r[2]
		if r[1] == "<none>" || r[2] == "<none>" {
			name = r[0]
		}
		refs = append(refs, model.Ref{ID: r[0], Name: name})
	}
	return refs, nil
}

func actionFor(id string) (action, bool) {
	for _, a := range actions {
		if catalog.ID(model.KindDocker, a.id) == id {
			return a, true
		}
	}
	return action{}, false
}

// batch limita quantas referências vão em cada comando.
const batch = 50

// Run executa a limpeza do item. Containers e imagens só são removidos se estavam no
// escaneamento e continuam parados ou sem uso agora.
func Run(ctx context.Context, run Runner, it model.Item) error {
	a, ok := actionFor(it.ID)
	if !ok {
		return errors.New("ação do Docker desconhecida")
	}
	if a.list == nil {
		return command(ctx, run, a.remove)
	}
	now, err := a.list(ctx, run)
	if err != nil {
		return fmt.Errorf("não foi possível reconferir o Docker; nada foi apagado: %w", err)
	}
	still := map[model.Ref]bool{}
	for _, r := range now {
		still[r] = true
	}
	var args []string
	for _, r := range it.Refs {
		if !still[r] {
			continue
		}
		if a.byName {
			args = append(args, r.Name)
		} else {
			args = append(args, r.ID)
		}
	}
	kept := len(it.Refs) - len(args)
	if len(args) == 0 {
		return errors.New("tudo mudou desde o escaneamento; nada foi apagado")
	}
	var fails []string
	for start := 0; start < len(args); start += batch {
		end := min(start+batch, len(args))
		if err := command(ctx, run, append(append([]string{}, a.remove...), args[start:end]...)); err != nil {
			fails = append(fails, err.Error())
		}
	}
	if len(fails) > 0 {
		return &model.PartialError{Msg: "parte pode não ter sido apagada: " + strings.Join(fails, "; ")}
	}
	if kept > 0 {
		return &model.PartialError{Msg: fmt.Sprintf("%d de %d foram mantidos porque mudaram desde o escaneamento", kept, len(it.Refs))}
	}
	return nil
}

func command(ctx context.Context, run Runner, argv []string) error {
	if out, err := run(ctx, "docker", argv...); err != nil {
		return fmt.Errorf("docker %s %s falhou: %s", argv[0], argv[1], strings.TrimSpace(string(out)))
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
