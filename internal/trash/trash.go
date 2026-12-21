// Package trash dá nome às pastas em processo de remoção.
//
// Antes de apagar, o cleaner renomeia a pasta para um destes nomes, ao lado do
// original. Assim uma remoção interrompida nunca deixa um node_modules ou .venv
// pela metade com o nome de sempre, e a sobra é reconhecida no próximo escaneamento.
package trash

import (
	"crypto/rand"
	"encoding/hex"
	"regexp"
)

const prefix = ".faxina-lixo-"

var pattern = regexp.MustCompile(`^\.faxina-lixo-[0-9a-f]{16}$`)

// NewName devolve um nome novo e imprevisível.
func NewName() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b) // crypto/rand.Read nunca devolve erro
	return prefix + hex.EncodeToString(b)
}

// Is diz se name foi gerado por NewName.
func Is(name string) bool { return pattern.MatchString(name) }
