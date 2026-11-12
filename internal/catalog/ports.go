package catalog

import (
	"context"
	"time"
)

// RawStore guarda e lê os arquivos brutos da lista (dados/bruto/). Nunca apaga.
type RawStore interface {
	// Read devolve o conteúdo de um arquivo pelo caminho relativo à pasta de dados.
	Read(ctx context.Context, path string) ([]byte, error)
	// List devolve todos os arquivos da lista guardados na pasta, em qualquer ordem.
	List(ctx context.Context) ([]SourceFile, error)
}

// Repository dá acesso ao catálogo no banco.
type Repository interface {
	// WithUF executa fn numa transação com a UF travada: worker, importador e admin
	// nunca aplicam a mesma UF ao mesmo tempo. Erro em fn desfaz tudo.
	WithUF(ctx context.Context, uf string, fn func(UFTx) error) error
	// RegisterSourceFile registra um arquivo bruto em source_files. Registrar de novo
	// não muda nada.
	RegisterSourceFile(ctx context.Context, f SourceFile) error
}

// AppliedFile é o último arquivo aplicado numa UF.
type AppliedFile struct {
	ListDate time.Time
	Rows     int
}

// UFTx é o catálogo de uma UF dentro da transação de WithUF.
type UFTx interface {
	// LastApplied devolve o último arquivo aplicado na UF; found é falso se nunca houve.
	LastApplied(ctx context.Context) (last AppliedFile, found bool, err error)
	// ListingsInUF devolve os imóveis ativos ou ausentes da UF.
	ListingsInUF(ctx context.Context) ([]Listing, error)
	// ListingsByCaixaID devolve os imóveis com esses números, de qualquer UF e situação.
	ListingsByCaixaID(ctx context.Context, ids []string) ([]Listing, error)
	// Cities devolve os municípios da UF.
	Cities(ctx context.Context) ([]City, error)
	// Save grava as mudanças.
	Save(ctx context.Context, file FileInfo, ch Changes) error
	// MarkApplied marca o arquivo como aplicado, com o número de imóveis lidos.
	MarkApplied(ctx context.Context, sha256 string, rows int) error
}
