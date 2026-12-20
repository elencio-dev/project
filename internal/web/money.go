package web

import (
	"errors"
	"fmt"
	"strings"

	"github.com/elencio-dev/project/internal/latepay"
)

var errMoney = errors.New("valor monetário inválido")

// ParseMoney converte "1234,56", "1.234,56", "1234.56" ou "R$ 1 234,56" em centavos.
// Aceita no máximo 2 casas decimais e rejeita sinais, letras e valores fora do intervalo.
func ParseMoney(s string) (int64, error) {
	s = strings.NewReplacer(" ", "", "\u00a0", "", "R$", "").Replace(strings.TrimSpace(s))
	if strings.Contains(s, ",") { // formato brasileiro: ponto separa milhares, vírgula os decimais
		if strings.Count(s, ",") > 1 {
			return 0, errMoney
		}
		s = strings.ReplaceAll(strings.ReplaceAll(s, ".", ""), ",", ".")
	}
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

// FormatMoney formata centavos como "R$ 1.234,56".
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
	s := fmt.Sprintf("R$ %s,%02d", b.String(), cents%100)
	if neg {
		s = "-" + s
	}
	return s
}

// FormatPercentBP formata pontos-base como porcentagem: 200 -> "2%", 1065 -> "10,65%", 150 -> "1,5%".
func FormatPercentBP(bp int) string {
	whole, frac := bp/100, bp%100
	switch {
	case frac == 0:
		return fmt.Sprintf("%d%%", whole)
	case frac%10 == 0:
		return fmt.Sprintf("%d,%d%%", whole, frac/10)
	}
	return fmt.Sprintf("%d,%02d%%", whole, frac)
}

var errPercent = errors.New("porcentagem inválida")

// ParsePercentBP converte "2", "2,5" ou "1.25" (porcentagem, no máximo 2 casas)
// em pontos-base, dentro de 0 a 100%.
func ParsePercentBP(s string) (int, error) {
	s = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(s), "%"))
	s = strings.ReplaceAll(s, ",", ".")
	whole, frac, _ := strings.Cut(s, ".")
	if whole == "" || len(whole) > 3 || len(frac) > 2 || strings.Count(s, ".") > 1 {
		return 0, errPercent
	}
	for len(frac) < 2 {
		frac += "0"
	}
	bp := 0
	for _, r := range whole + frac {
		if r < '0' || r > '9' {
			return 0, errPercent
		}
		bp = bp*10 + int(r-'0')
	}
	if bp > latepay.MaxRateBP {
		return 0, errPercent
	}
	return bp, nil
}
