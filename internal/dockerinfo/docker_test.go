package dockerinfo

import (
	"context"
	"errors"
	"strings"
	"testing"
)

const sample = `{"Type":"Images","TotalCount":"86","Active":"39","Size":"27.61GB","Reclaimable":"19.8GB (71%)"}
{"Type":"Containers","TotalCount":"54","Active":"3","Size":"1.575GB","Reclaimable":"1.571GB (99%)"}
{"Type":"Local Volumes","TotalCount":"91","Active":"28","Size":"7.937GB","Reclaimable":"4.954GB (62%)"}
{"Type":"Build Cache","TotalCount":"134","Active":"0","Size":"3.799GB","Reclaimable":"1.59GB"}
`

func fake(out string, err error) Runner {
	return func(context.Context, string, ...string) ([]byte, error) { return []byte(out), err }
}

func TestParseSize(t *testing.T) {
	for in, want := range map[string]int64{"19.8GB (71%)": 19_800_000_000, "1.5kB": 1500, "0B": 0, "2MB": 2_000_000, "lixo": 0, "": 0, "-3GB": 0} {
		if got := ParseSize(in); got != want {
			t.Errorf("%q: got %d, want %d", in, got, want)
		}
	}
}

func TestScanOffersOnlyWhitelistedItemsAndNotesVolumes(t *testing.T) {
	items, note := Scan(context.Background(), fake(sample, nil))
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
}

func TestScanWhenDockerMissing(t *testing.T) {
	items, note := Scan(context.Background(), fake("", errors.New("not found")))
	if len(items) != 0 || note == "" {
		t.Errorf("got %v %q", items, note)
	}
}

func TestRunOnlyKnownActions(t *testing.T) {
	var got []string
	run := func(_ context.Context, name string, args ...string) ([]byte, error) {
		got = append([]string{name}, args...)
		return nil, nil
	}
	items, _ := Scan(context.Background(), fake(sample, nil))
	for _, it := range items {
		if err := Run(context.Background(), run, it.ID); err != nil {
			t.Fatal(err)
		}
		if got[0] != "docker" || strings.Contains(strings.Join(got, " "), "volume") {
			t.Errorf("comando inesperado: %v", got)
		}
	}
	if err := Run(context.Background(), run, "abc; rm -rf /"); err == nil {
		t.Error("id desconhecido devia falhar")
	}
}

func TestRunReportsFailure(t *testing.T) {
	items, _ := Scan(context.Background(), fake(sample, nil))
	err := Run(context.Background(), fake("permission denied", errors.New("exit 1")), items[0].ID)
	if err == nil || !strings.Contains(err.Error(), "permission denied") {
		t.Errorf("got %v", err)
	}
}
