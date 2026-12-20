package latepay

import (
	"testing"
	"time"
)

func day(s string) time.Time {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestJurosKnownValues(t *testing.T) {
	p := DefaultParams() // 1% ao mês pro rata die
	tests := []struct {
		name      string
		principal int64
		days      int
		want      int64
	}{
		{"R$ 1.000, 30 dias = 1 mês", 100000, 30, 1000},
		{"R$ 1.000, 29 dias", 100000, 29, 967}, // 966,67 -> 967
		{"R$ 1.000, 1 dia", 100000, 1, 33},     // 33,33 -> 33
		{"zero dias", 100000, 0, 0},
		{"dias negativos", 100000, -5, 0},
		{"valor pequeno sem juros visíveis", 1, 1, 0},
		{"valor alto, 1 ano", 100_000_000_000, 360, 12_000_000_000},
	}
	for _, tt := range tests {
		got, err := p.Juros(tt.principal, tt.days)
		if err != nil {
			t.Fatalf("%s: erro inesperado: %v", tt.name, err)
		}
		if got != tt.want {
			t.Errorf("%s: got %d, want %d", tt.name, got, tt.want)
		}
	}
}

func TestJurosRoundsHalfUp(t *testing.T) {
	// 1500 × 1% × 1/30 = 0,5 centavo -> arredonda para 1
	got, err := DefaultParams().Juros(1500, 1)
	if err != nil || got != 1 {
		t.Fatalf("got %d, %v; want 1", got, err)
	}
}

func TestMulta(t *testing.T) {
	tests := []struct {
		name      string
		p         Params
		principal int64
		days      int
		want      int64
	}{
		{"2% de R$ 1.000", DefaultParams(), 100000, 1, 2000},
		{"sem atraso, sem multa", DefaultParams(), 100000, 0, 0},
		{"multa zero no contrato", Params{MultaBP: 0, JurosMensaisBP: 100}, 100000, 10, 0},
		{"meio centavo sobe", Params{MultaBP: 100}, 50, 1, 1}, // 50 × 1% = 0,5
		{"10% de R$ 33,33", Params{MultaBP: 1000}, 3333, 3, 333},
	}
	for _, tt := range tests {
		got, err := tt.p.Multa(tt.principal, tt.days)
		if err != nil {
			t.Fatalf("%s: %v", tt.name, err)
		}
		if got != tt.want {
			t.Errorf("%s: got %d, want %d", tt.name, got, tt.want)
		}
	}
}

func TestRejectsInvalidInput(t *testing.T) {
	p := DefaultParams()
	for _, v := range []int64{0, -1, MaxPrincipalCents + 1} {
		if _, err := p.Juros(v, 10); err != ErrInvalidPrincipal {
			t.Errorf("juros principal %d: esperava ErrInvalidPrincipal, got %v", v, err)
		}
		if _, err := p.Multa(v, 10); err != ErrInvalidPrincipal {
			t.Errorf("multa principal %d: esperava ErrInvalidPrincipal, got %v", v, err)
		}
	}
	for _, bad := range []Params{{MultaBP: -1}, {MultaBP: MaxRateBP + 1}, {JurosMensaisBP: -1}, {JurosMensaisBP: MaxRateBP + 1}} {
		if _, err := bad.Calculate(100000, day("2026-01-01"), day("2026-02-01")); err != ErrInvalidRate {
			t.Errorf("%+v: esperava ErrInvalidRate, got %v", bad, err)
		}
	}
}

func TestDaysOverdue(t *testing.T) {
	due := day("2026-03-10")
	tests := []struct {
		asOf string
		want int
	}{
		{"2026-03-01", 0},
		{"2026-03-10", 0}, // no próprio dia ainda não há atraso
		{"2026-03-11", 1},
		{"2026-04-09", 30},
	}
	for _, tt := range tests {
		if got := DaysOverdue(due, day(tt.asOf)); got != tt.want {
			t.Errorf("asOf %s: got %d, want %d", tt.asOf, got, tt.want)
		}
	}
}

func TestCalculate(t *testing.T) {
	p := DefaultParams()
	// R$ 1.000, vencida há 29 dias: multa 20,00 + juros 9,67
	r, err := p.Calculate(100000, day("2026-03-10"), day("2026-04-08"))
	if err != nil {
		t.Fatal(err)
	}
	want := Result{DaysOverdue: 29, MultaCents: 2000, JurosCents: 967, TotalCents: 102967}
	if r != want {
		t.Errorf("got %+v, want %+v", r, want)
	}
	// ainda no prazo: só o principal
	r, err = p.Calculate(100000, day("2026-03-10"), day("2026-03-10"))
	if err != nil {
		t.Fatal(err)
	}
	if r.TotalCents != 100000 || r.MultaCents != 0 || r.JurosCents != 0 {
		t.Errorf("no prazo: got %+v", r)
	}
}

func TestStageFor(t *testing.T) {
	tests := []struct {
		days int
		want Stage
	}{{-3, StageNotDue}, {0, StageNotDue}, {1, StageFriendly}, {6, StageFriendly}, {7, StageFirm}, {20, StageFirm}, {21, StageFormal}, {400, StageFormal}}
	for _, tt := range tests {
		if got := StageFor(tt.days); got != tt.want {
			t.Errorf("%d dias: got %v, want %v", tt.days, got, tt.want)
		}
	}
}

func TestDefaultDue(t *testing.T) {
	if got := DefaultDue(day("2026-01-15")); !got.Equal(day("2026-02-14")) {
		t.Errorf("got %v", got)
	}
}
