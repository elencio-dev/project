package dockerinfo

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/elencio-dev/project/internal/model"
)

const sample = `{"Type":"Images","TotalCount":"86","Active":"39","Size":"27.61GB","Reclaimable":"19.8GB (71%)"}
{"Type":"Containers","TotalCount":"54","Active":"3","Size":"1.575GB","Reclaimable":"1.571GB (99%)"}
{"Type":"Local Volumes","TotalCount":"91","Active":"28","Size":"7.937GB","Reclaimable":"4.954GB (62%)"}
{"Type":"Build Cache","TotalCount":"134","Active":"0","Size":"3.799GB","Reclaimable":"1.59GB"}
`

// daemon simula o docker: responde às consultas e anota os comandos que alteram algo.
type daemon struct {
	containers, used, images string
	rmErr                    error
	changes                  []string
}

func (d *daemon) run(_ context.Context, name string, args ...string) ([]byte, error) {
	line := strings.Join(args, " ")
	switch {
	case name != "docker":
		return nil, errors.New("só o docker pode ser chamado")
	case strings.HasPrefix(line, "system df"):
		return []byte(sample), nil
	case strings.HasPrefix(line, "container ls") && strings.Contains(line, ".State"):
		return []byte(d.containers), nil
	case strings.HasPrefix(line, "container ls"):
		var ids string
		for _, l := range strings.Split(strings.TrimSpace(d.containers), "\n") {
			ids += strings.Split(l, "\t")[0] + "\n"
		}
		return []byte(ids), nil
	case strings.HasPrefix(line, "container inspect"):
		return []byte(d.used), nil
	case strings.HasPrefix(line, "image ls"):
		return []byte(d.images), nil
	}
	d.changes = append(d.changes, line)
	return []byte("detalhe do docker"), d.rmErr
}

func newDaemon() *daemon {
	return &daemon{
		containers: "c1\texited\tvelho\nc2\trunning\tbanco\nc3\tcreated\tnovo\nc4\trestarting\tteimoso\nc5\tpaused\tpausado\n",
		used:       "i1\n",
		images:     "i1\tpostgres\t17\ni2\tapp\tlatest\ni3\t<none>\t<none>\n",
	}
}

func item(t *testing.T, d *daemon, name string) model.Item {
	t.Helper()
	items, _ := Scan(context.Background(), d.run)
	for _, it := range items {
		if strings.HasPrefix(it.Name, name) {
			return it
		}
	}
	t.Fatalf("item %q não encontrado em %+v", name, items)
	return model.Item{}
}

func TestParseSize(t *testing.T) {
	for in, want := range map[string]int64{"19.8GB (71%)": 19_800_000_000, "1.5kB": 1500, "0B": 0, "2MB": 2_000_000, "lixo": 0, "": 0, "-3GB": 0} {
		if got := ParseSize(in); got != want {
			t.Errorf("%q: got %d, want %d", in, got, want)
		}
	}
}

func TestScanOffersOnlyKnownItemsAndNotesVolumes(t *testing.T) {
	d := newDaemon()
	items, note := Scan(context.Background(), d.run)
	if len(items) != 3 {
		t.Fatalf("esperava 3 itens (sem volumes), got %d: %+v", len(items), items)
	}
	for _, it := range items {
		if strings.Contains(strings.ToLower(it.Name), "volume") {
			t.Errorf("volumes nunca podem ser oferecidos: %+v", it)
		}
	}
	if !strings.Contains(note, "não os apaga") {
		t.Errorf("nota sobre volumes ausente: %q", note)
	}
	if len(d.changes) != 0 {
		t.Errorf("escanear não pode alterar nada: %v", d.changes)
	}
}

func TestScanNamesExactlyWhatWouldBeRemoved(t *testing.T) {
	d := newDaemon()
	if got := strings.Join(item(t, d, "Containers").Contents, ","); got != "velho,novo" {
		t.Errorf("containers: %q", got)
	}
	if got := strings.Join(item(t, d, "Imagens").Contents, ","); got != "app:latest,i3" {
		t.Errorf("imagens: %q", got)
	}
}

func TestScanWhenDockerMissing(t *testing.T) {
	run := func(context.Context, string, ...string) ([]byte, error) { return nil, errors.New("not found") }
	items, note := Scan(context.Background(), run)
	if len(items) != 0 || note == "" {
		t.Errorf("got %v %q", items, note)
	}
}

func TestRunRemovesOnlyWhatWasScanned(t *testing.T) {
	d := newDaemon()
	containers, images := item(t, d, "Containers"), item(t, d, "Imagens")
	// Depois do escaneamento: o banco parou e surgiu uma imagem nova.
	d.containers = strings.Replace(d.containers, "c2\trunning", "c2\texited", 1)
	d.images += "i9\tnova\t1\n"
	for _, it := range []model.Item{containers, images} {
		if err := Run(context.Background(), d.run, it); err != nil {
			t.Fatal(err)
		}
	}
	want := "container rm c1 c3|image rm app:latest i3"
	if got := strings.Join(d.changes, "|"); got != want {
		t.Errorf("comandos:\n got %s\nwant %s", got, want)
	}
}

func TestRunKeepsWhatChangedSinceScan(t *testing.T) {
	d := newDaemon()
	containers, images := item(t, d, "Containers"), item(t, d, "Imagens")
	d.containers = strings.Replace(d.containers, "c1\texited", "c1\trunning", 1) // voltou a rodar
	d.images = strings.Replace(d.images, "i2\tapp", "i7\tapp", 1)                // a tag aponta para outra imagem
	for _, it := range []model.Item{containers, images} {
		var partial *model.PartialError
		if err := Run(context.Background(), d.run, it); !errors.As(err, &partial) {
			t.Errorf("%s: esperava aviso do que foi mantido, got %v", it.Name, err)
		}
	}
	if got := strings.Join(d.changes, "|"); got != "container rm c3|image rm i3" {
		t.Errorf("comandos: %s", got)
	}
}

func TestRunWhenEverythingChangedDoesNothing(t *testing.T) {
	d := newDaemon()
	it := item(t, d, "Containers")
	d.containers = "c2\trunning\tbanco\n"
	if err := Run(context.Background(), d.run, it); err == nil || len(d.changes) != 0 {
		t.Errorf("err=%v comandos=%v", err, d.changes)
	}
}

func TestRunRefusesUnknownIDAndReportsFailure(t *testing.T) {
	d := newDaemon()
	if err := Run(context.Background(), d.run, model.Item{ID: "abc; rm -rf /"}); err == nil || len(d.changes) != 0 {
		t.Error("id desconhecido devia falhar sem executar nada")
	}
	it := item(t, d, "Containers")
	d.rmErr = errors.New("exit 1")
	if err := Run(context.Background(), d.run, it); err == nil || !strings.Contains(err.Error(), "detalhe do docker") {
		t.Errorf("got %v", err)
	}
}

func TestRunBuildCache(t *testing.T) {
	d := newDaemon()
	if err := Run(context.Background(), d.run, item(t, d, "Build cache")); err != nil {
		t.Fatal(err)
	}
	if len(d.changes) != 1 || d.changes[0] != "builder prune -f" {
		t.Errorf("comandos: %v", d.changes)
	}
}
