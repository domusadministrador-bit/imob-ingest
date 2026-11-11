// Package log monta o logger do processo: slog em JSON.
package log

import (
	"io"
	"log/slog"
)

// New devolve um logger JSON no nível pedido. Mensagens voltadas ao operador ficam em
// português (AGENTS.md, seção 4).
func New(w io.Writer, level slog.Level) *slog.Logger {
	return slog.New(slog.NewJSONHandler(w, &slog.HandlerOptions{Level: level}))
}

// Discard devolve um logger que não escreve nada, para testes.
func Discard() *slog.Logger {
	return slog.New(slog.DiscardHandler)
}
