// Package latepay calcula multa e juros de mora de faturas vencidas, segundo a
// prática brasileira: multa moratória única (cláusula penal) mais juros de mora
// pro rata die, ambos conforme o que foi combinado no contrato.
//
// Quando o contrato é omisso, o Código Civil (art. 406, redação da Lei 14.905/2024)
// aplica a taxa legal (Selic menos IPCA, nunca negativa) e a correção monetária
// pelo IPCA (art. 389). Esses índices mudam todo mês, por isso o programa não os
// embute: o usuário informa a multa e os juros do seu contrato (padrão 2% e 1% ao mês).
//
// Todos os valores monetários são inteiros em centavos: nunca usamos float para dinheiro.
package latepay

import (
	"errors"
	"math/big"
	"time"
)

const (
	// DefaultMultaBP é a multa moratória usual: 2% (200 pontos-base).
	DefaultMultaBP = 200
	// DefaultJurosMensaisBP são os juros de mora usuais: 1% ao mês (100 pontos-base).
	DefaultJurosMensaisBP = 100
	// MaxRateBP limita multa e juros aceites (100%).
	MaxRateBP = 10000
	// MaxPrincipalCents limita o valor aceite (10^11 centavos = 1 bilhão de reais).
	MaxPrincipalCents = 100_000_000_000
	daysPerMonth      = 30
)

// Params reúne as taxas do contrato de uma fatura.
type Params struct {
	MultaBP        int // multa moratória única, em pontos-base (2% = 200)
	JurosMensaisBP int // juros de mora ao mês, em pontos-base (1% = 100)
}

// DefaultParams devolve 2% de multa e 1% ao mês de juros.
func DefaultParams() Params {
	return Params{MultaBP: DefaultMultaBP, JurosMensaisBP: DefaultJurosMensaisBP}
}

// Valid indica se as taxas estão dentro dos limites aceites.
func (p Params) Valid() bool {
	return p.MultaBP >= 0 && p.MultaBP <= MaxRateBP && p.JurosMensaisBP >= 0 && p.JurosMensaisBP <= MaxRateBP
}

// Result descreve o que o credor pode reclamar numa data.
type Result struct {
	DaysOverdue int
	MultaCents  int64
	JurosCents  int64
	TotalCents  int64 // principal + multa + juros
}

// ErrInvalidPrincipal indica um valor fora do intervalo aceite.
var ErrInvalidPrincipal = errors.New("latepay: valor inválido")

// ErrInvalidRate indica multa ou juros fora do intervalo aceite.
var ErrInvalidRate = errors.New("latepay: taxa inválida")

// dateOnly normaliza para meia-noite UTC, ignorando hora e fuso.
func dateOnly(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// DaysOverdue devolve quantos dias passaram desde o vencimento. Multa e juros
// contam a partir do dia seguinte ao vencimento; antes disso devolve 0.
func DaysOverdue(due, asOf time.Time) int {
	d := int(dateOnly(asOf).Sub(dateOnly(due)).Hours() / 24)
	if d < 0 {
		return 0
	}
	return d
}

// roundDiv devolve num/den arredondado meio para cima (num >= 0, den > 0).
func roundDiv(num, den *big.Int) int64 {
	num.Mul(num, big.NewInt(2))
	num.Add(num, den)
	num.Div(num, new(big.Int).Mul(den, big.NewInt(2)))
	return num.Int64()
}

func checkPrincipal(principalCents int64) error {
	if principalCents <= 0 || principalCents > MaxPrincipalCents {
		return ErrInvalidPrincipal
	}
	return nil
}

// Multa calcula a multa moratória única: principal × multa. Só existe se há atraso.
func (p Params) Multa(principalCents int64, days int) (int64, error) {
	if err := checkPrincipal(principalCents); err != nil {
		return 0, err
	}
	if !p.Valid() {
		return 0, ErrInvalidRate
	}
	if days <= 0 || p.MultaBP == 0 {
		return 0, nil
	}
	num := new(big.Int).Mul(big.NewInt(principalCents), big.NewInt(int64(p.MultaBP)))
	return roundDiv(num, big.NewInt(10000)), nil
}

// Juros calcula juros simples pro rata die: principal × taxa mensal × dias/30,
// arredondado ao centavo (meio para cima), com aritmética inteira exata.
func (p Params) Juros(principalCents int64, days int) (int64, error) {
	if err := checkPrincipal(principalCents); err != nil {
		return 0, err
	}
	if !p.Valid() {
		return 0, ErrInvalidRate
	}
	if days <= 0 || p.JurosMensaisBP == 0 {
		return 0, nil
	}
	num := new(big.Int).Mul(big.NewInt(principalCents), big.NewInt(int64(p.JurosMensaisBP)))
	num.Mul(num, big.NewInt(int64(days)))
	return roundDiv(num, big.NewInt(10000*daysPerMonth)), nil
}

// Calculate devolve multa, juros e total reclamável a `asOf`.
// Uma fatura ainda não vencida (ou paga) não gera nada.
func (p Params) Calculate(principalCents int64, due, asOf time.Time) (Result, error) {
	days := DaysOverdue(due, asOf)
	multa, err := p.Multa(principalCents, days)
	if err != nil {
		return Result{}, err
	}
	juros, err := p.Juros(principalCents, days)
	if err != nil {
		return Result{}, err
	}
	return Result{DaysOverdue: days, MultaCents: multa, JurosCents: juros, TotalCents: principalCents + multa + juros}, nil
}

// Stage é o estágio de cobrança sugerido consoante o atraso.
type Stage int

const (
	StageNotDue   Stage = iota // ainda dentro do prazo
	StageFriendly              // 1–6 dias: lembrete cordial
	StageFirm                  // 7–20 dias: aviso firme
	StageFormal                // 21+ dias: notificação formal com multa e juros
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

// DefaultDue devolve o vencimento sugerido: 30 dias após a emissão.
func DefaultDue(issue time.Time) time.Time { return dateOnly(issue).AddDate(0, 0, 30) }
