package caixa

import "fmt"

// Outcome classifica a resposta de uma requisição da lista.
type Outcome string

const (
	OutcomeValid   Outcome = "valid"   // HTTP 200 com uma lista aceita pela validação
	OutcomeBlocked Outcome = "blocked" // sinal de bloqueio: quem chama tem de parar tudo
	OutcomeFailed  Outcome = "failed"  // erro HTTP ou conteúdo inválido
)

// Classify decide se uma resposta é lista válida, bloqueio ou falha. Coletor, probe e
// worker passam por aqui, então a decisão "isto é bloqueio" fica num lugar só.
func Classify(status int, location string, body []byte) (Outcome, Meta, error) {
	if LooksBlocked(status, location, body) {
		return OutcomeBlocked, Meta{}, ErrBlocked
	}
	if status != 200 {
		return OutcomeFailed, Meta{}, fmt.Errorf("HTTP %d", status)
	}
	meta, err := Validate(body)
	if err != nil {
		return OutcomeFailed, Meta{}, err
	}
	return OutcomeValid, meta, nil
}
