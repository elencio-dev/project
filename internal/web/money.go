package web

import (
	"errors"
	"fmt"
	"strings"

	"github.com/elencio-dev/project/internal/latepay"
)

var errMoney = errors.New("valor monetário inválido")

// ParseMoney converte "1234,56", "1234.56" ou "1 234,56" em centavos.
// Aceita no máximo 2 casas decimais e rejeita sinais, letras e valores fora do intervalo.
func ParseMoney(s string) (int64, error) {
	s = strings.NewReplacer(" ", "", "\u00a0", "").Replace(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, ",", ".")
	if s == "" || strings.Count(s, ".") > 1 {
		return 0, errMoney
	}
	whole, frac, _ := strings.Cut(s, ".")
	if whole == "" || len(whole) > 12 || len(frac) > 2 {
		return 0, errMoney
	}
	for _, r := range whole + frac {
		if r < '0' || r > '9' {
			return 0, errMoney
		}
	}
	for len(frac) < 2 {
		frac += "0"
	}
	var cents int64
	for _, r := range whole + frac {
		cents = cents*10 + int64(r-'0')
	}
	if cents <= 0 || cents > latepay.MaxPrincipalCents {
		return 0, errMoney
	}
	return cents, nil
}

// FormatMoney formata centavos como "1.234,56 EUR".
func FormatMoney(cents int64) string {
	neg := cents < 0
	if neg {
		cents = -cents
	}
	whole := fmt.Sprintf("%d", cents/100)
	var b strings.Builder
	for i, r := range whole {
		if i > 0 && (len(whole)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(r)
	}
	s := fmt.Sprintf("%s,%02d EUR", b.String(), cents%100)
	if neg {
		s = "-" + s
	}
	return s
}

// FormatPercentBP formata pontos-base como percentagem: 1065 -> "10,65%".
func FormatPercentBP(bp int) string {
	return fmt.Sprintf("%d,%02d%%", bp/100, bp%100)
}
