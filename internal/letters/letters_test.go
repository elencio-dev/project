package letters

import (
	"strings"
	"testing"

	"github.com/elencio-dev/project/internal/latepay"
)

func sample(stage latepay.Stage) Data {
	return Data{
		SenderName: "Ana Freelancer", ClientName: "ACME Lda", InvoiceNumber: "FT 2026/12",
		DueDate: "2026-01-10", DaysOverdue: 30, Principal: "1000,00 EUR", Interest: "8,75 EUR",
		Compensation: "40,00 EUR", Total: "1048,75 EUR", AnnualRate: "10,65%", Stage: stage,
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
			if !strings.Contains(out, "FT 2026/12") || !strings.Contains(out, "ACME Lda") {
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
	for _, want := range []string{"1000,00 EUR", "8,75 EUR", "40,00 EUR", "1048,75 EUR", "10,65%"} {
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
