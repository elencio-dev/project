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

func TestInterestKnownValues(t *testing.T) {
	p := NewParams(265) // 2,65% + 8% = 10,65% ao ano
	tests := []struct {
		name      string
		principal int64
		days      int
		want      int64
	}{
		{"1000 EUR 30 dias", 100000, 30, 875},     // 875,34 cêntimos -> 875
		{"1000 EUR 365 dias", 100000, 365, 10650}, // exatamente 10,65%
		{"zero dias", 100000, 0, 0},
		{"dias negativos", 100000, -5, 0},
		{"valor pequeno sem juros visíveis", 1, 1, 0},
		{"valor alto", 100_000_000_000, 365, 10_650_000_000},
	}
	for _, tt := range tests {
		got, err := p.Interest(tt.principal, tt.days)
		if err != nil {
			t.Fatalf("%s: erro inesperado: %v", tt.name, err)
		}
		if got != tt.want {
			t.Errorf("%s: got %d, want %d", tt.name, got, tt.want)
		}
	}
}

func TestInterestRejectsInvalidPrincipal(t *testing.T) {
	p := NewParams(265)
	for _, v := range []int64{0, -1, MaxPrincipalCents + 1} {
		if _, err := p.Interest(v, 10); err != ErrInvalidPrincipal {
			t.Errorf("principal %d: esperava ErrInvalidPrincipal, got %v", v, err)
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

func TestDaysOverdueIgnoresTimeOfDay(t *testing.T) {
	due := time.Date(2026, 3, 10, 23, 59, 0, 0, time.UTC)
	asOf := time.Date(2026, 3, 11, 0, 1, 0, 0, time.UTC)
	if got := DaysOverdue(due, asOf); got != 1 {
		t.Errorf("got %d, want 1", got)
	}
}

func TestCalculate(t *testing.T) {
	p := NewParams(265)
	r, err := p.Calculate(100000, day("2026-01-01"), day("2026-01-31"))
	if err != nil {
		t.Fatal(err)
	}
	want := Result{DaysOverdue: 30, InterestCents: 875, CompensationCents: 4000, TotalCents: 100000 + 875 + 4000}
	if r != want {
		t.Errorf("got %+v, want %+v", r, want)
	}
}

func TestCalculateNotDueHasNoCharges(t *testing.T) {
	p := NewParams(265)
	r, err := p.Calculate(50000, day("2026-06-30"), day("2026-06-01"))
	if err != nil {
		t.Fatal(err)
	}
	if r.InterestCents != 0 || r.CompensationCents != 0 || r.TotalCents != 50000 {
		t.Errorf("fatura não vencida não deve gerar encargos: %+v", r)
	}
}

func TestStageFor(t *testing.T) {
	tests := map[int]Stage{-3: StageNotDue, 0: StageNotDue, 1: StageFriendly, 6: StageFriendly, 7: StageFirm, 20: StageFirm, 21: StageFormal, 400: StageFormal}
	for d, want := range tests {
		if got := StageFor(d); got != want {
			t.Errorf("days %d: got %v, want %v", d, got, want)
		}
	}
}

func TestDefaultDue(t *testing.T) {
	if got := DefaultDue(day("2026-01-15")); !got.Equal(day("2026-02-14")) {
		t.Errorf("got %v", got)
	}
}

func TestInterestRoundsHalfUp(t *testing.T) {
	// 365 cêntimos a 1% ao ano durante 50 dias = exatamente 0,5 cêntimo -> 1
	p := Params{ReferenceRateBP: 0, MarginBP: 100}
	got, err := p.Interest(365, 50)
	if err != nil || got != 1 {
		t.Errorf("got %d, %v; want 1", got, err)
	}
	got, _ = p.Interest(365, 49) // 0,49 -> 0
	if got != 0 {
		t.Errorf("got %d; want 0", got)
	}
}
