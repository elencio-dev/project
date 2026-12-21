// Package humanize formata tamanhos para leitura humana.
package humanize

import "fmt"

// Bytes formata bytes em unidades binárias legíveis.
func Bytes(b int64) string {
	const k = 1024.0
	v := float64(b)
	for _, u := range []string{"B", "KiB", "MiB", "GiB", "TiB"} {
		if v < k || u == "TiB" {
			if u == "B" {
				return fmt.Sprintf("%d B", b)
			}
			return fmt.Sprintf("%.1f %s", v, u)
		}
		v /= k
	}
	return ""
}
