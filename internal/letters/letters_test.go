package letters

import (
	"strings"
	"testing"

	"github.com/elencio-dev/project/internal/latepay"
)

func sample(stage latepay.Stage) Data {
	return Data{
		SenderName: "Ana Freelancer", ClientName: "ACME Ltda", InvoiceNumber: "FT 2026/12",
		DueDate: "10/01/2026", DaysOverdue: 30, Principal: "R$ 1.000,00", Multa: "R$ 20,00",
		Juros: "R$ 10,00", Total: "R$ 1.030,00", MultaRate: "2%", JurosRate: "1% ao mês", Stage: stage,
	}
}

func TestRenderAllStagesAndLanguages(t *testing.T) {
	stages := []latepay.Stage{latepay.StageNotDue, latepay.StageFriendly, latepay.StageFirm, latepay.StageFormal}
	for _, lang := range []Lang{PT, EN} {
		for _, st := range stages {
			out, err := Render(lang, sample(st))
			if err != nil {
				t.Fatalf("%s/%s: %v", lang, st, err)
			}
			if !strings.Contains(out, "FT 2026/12") || !strings.Contains(out, "ACME Ltda") {
				t.Errorf("%s/%s: faltam dados na carta:\n%s", lang, st, out)
			}
			if strings.Contains(out, "{{") || strings.Contains(out, "<no value>") {
				t.Errorf("%s/%s: modelo mal preenchido:\n%s", lang, st, out)
			}
		}
	}
}

func TestFormalLetterListsAmounts(t *testing.T) {
	out, err := Render(PT, sample(latepay.StageFormal))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"R$ 1.000,00", "R$ 20,00", "R$ 10,00", "R$ 1.030,00", "2%", "1% ao mês"} {
		if !strings.Contains(out, want) {
			t.Errorf("carta formal sem %q", want)
		}
	}
}

func TestParseLang(t *testing.T) {
	if ParseLang("EN") != EN || ParseLang("xx") != PT || ParseLang("") != PT {
		t.Error("ParseLang inesperado")
	}
}
