// Package random sorteia valores com o gerador criptográfico do sistema.
package random

import (
	"crypto/rand"
	"fmt"
	"math/big"
)

// Codes sorteia códigos numéricos de 6 dígitos, com zeros à esquerda.
type Codes struct{}

// NewCode devolve um código de 000000 a 999999.
func (Codes) NewCode() string {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		panic(err) // o gerador do sistema não falha; se falhar, não há como seguir com segurança
	}
	return fmt.Sprintf("%06d", n.Int64())
}
