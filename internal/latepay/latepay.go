// Package latepay calcula juros de mora e indemnização fixa segundo a
// Diretiva 2011/7/UE (combate aos atrasos de pagamento em transações comerciais).
//
// Todos os valores monetários são inteiros em centavos: nunca usamos float para dinheiro.
package latepay

import (
	"errors"
	"math/big"
	"time"
)

const (
	// DefaultMarginBP é a margem mínima da diretiva: 8 pontos percentuais (800 pontos-base).
	DefaultMarginBP = 800
	// DefaultFixedCompensationCents é a indemnização fixa mínima da diretiva: 40 EUR.
	DefaultFixedCompensationCents = 4000
	// MaxPrincipalCents limita o valor aceite (10^11 centavos = 1 000 milhões).
	MaxPrincipalCents = 100_000_000_000
	daysPerYear       = 365
)

// Params reúne as taxas aplicáveis. A taxa de referência do BCE é a das
// operações principais de refinanciamento em vigor a 1 de janeiro ou 1 de julho
// do semestre em que o atraso ocorre (os Estados-Membros podem diferir; confirme
// sempre a regra nacional).
type Params struct {
	ReferenceRateBP        int   // taxa de referência em pontos-base (2,65% = 265)
	MarginBP               int   // margem em pontos-base (8% = 800)
	FixedCompensationCents int64 // indemnização fixa por fatura em atraso
}

// NewParams cria parâmetros com a margem e a indemnização por omissão da diretiva.
func NewParams(referenceRateBP int) Params {
	return Params{
		ReferenceRateBP:        referenceRateBP,
		MarginBP:               DefaultMarginBP,
		FixedCompensationCents: DefaultFixedCompensationCents,
	}
}

// AnnualRateBP devolve a taxa anual total (referência + margem) em pontos-base.
func (p Params) AnnualRateBP() int { return p.ReferenceRateBP + p.MarginBP }

// Result descreve o que o credor pode reclamar numa data.
type Result struct {
	DaysOverdue       int
	InterestCents     int64
	CompensationCents int64
	TotalCents        int64 // capital + juros + indemnização
}

// ErrInvalidPrincipal indica um capital fora do intervalo aceite.
var ErrInvalidPrincipal = errors.New("latepay: capital inválido")

// dateOnly normaliza para meia-noite UTC, ignorando hora e fuso.
func dateOnly(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// DaysOverdue devolve quantos dias passaram desde o vencimento. Os juros
// contam a partir do dia seguinte ao vencimento; antes disso devolve 0.
func DaysOverdue(due, asOf time.Time) int {
	d := int(dateOnly(asOf).Sub(dateOnly(due)).Hours() / 24)
	if d < 0 {
		return 0
	}
	return d
}

// Interest calcula juros simples: capital × taxa anual × dias/365, arredondado
// ao centavo (meio para cima), usando aritmética inteira exata.
func (p Params) Interest(principalCents int64, days int) (int64, error) {
	if principalCents <= 0 || principalCents > MaxPrincipalCents {
		return 0, ErrInvalidPrincipal
	}
	if days <= 0 || p.AnnualRateBP() <= 0 {
		return 0, nil
	}
	num := new(big.Int).Mul(big.NewInt(principalCents), big.NewInt(int64(p.AnnualRateBP())))
	num.Mul(num, big.NewInt(int64(days)))
	den := big.NewInt(10000 * daysPerYear)
	// arredondamento meio para cima: (2*num + den) / (2*den)
	num.Mul(num, big.NewInt(2))
	num.Add(num, den)
	num.Div(num, new(big.Int).Mul(den, big.NewInt(2)))
	return num.Int64(), nil
}

// Calculate devolve juros, indemnização e total reclamável a `asOf`.
// Uma fatura ainda não vencida (ou paga) não gera nada.
func (p Params) Calculate(principalCents int64, due, asOf time.Time) (Result, error) {
	days := DaysOverdue(due, asOf)
	interest, err := p.Interest(principalCents, days)
	if err != nil {
		return Result{}, err
	}
	r := Result{DaysOverdue: days, InterestCents: interest, TotalCents: principalCents}
	if days > 0 {
		r.CompensationCents = p.FixedCompensationCents
	}
	r.TotalCents += r.InterestCents + r.CompensationCents
	return r, nil
}

// Stage é o estágio de cobrança sugerido consoante o atraso.
type Stage int

const (
	StageNotDue   Stage = iota // ainda dentro do prazo
	StageFriendly              // 1–6 dias: lembrete cordial
	StageFirm                  // 7–20 dias: aviso firme
	StageFormal                // 21+ dias: interpelação formal com juros
)

func (s Stage) String() string {
	switch s {
	case StageFriendly:
		return "friendly"
	case StageFirm:
		return "firm"
	case StageFormal:
		return "formal"
	}
	return "not_due"
}

// StageFor devolve o estágio recomendado para um número de dias de atraso.
func StageFor(daysOverdue int) Stage {
	switch {
	case daysOverdue <= 0:
		return StageNotDue
	case daysOverdue < 7:
		return StageFriendly
	case daysOverdue < 21:
		return StageFirm
	default:
		return StageFormal
	}
}

// DefaultDue devolve a data de vencimento supletiva de 30 dias após a emissão.
func DefaultDue(issue time.Time) time.Time { return dateOnly(issue).AddDate(0, 0, 30) }
