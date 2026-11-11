// Package migrations embute as migrações do goose no binário.
//
// Cada arquivo tem ida (-- +goose Up) e volta (-- +goose Down). O sqlc lê esta mesma
// pasta como esquema. Para criar uma migração: make migrate-new name=descricao.
package migrations

import "embed"

// FS contém os arquivos .sql desta pasta.
//
//go:embed *.sql
var FS embed.FS
