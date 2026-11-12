package geo

import (
	"context"
	"time"
)

// FinishedJob é uma tarefa que o geocodificador terminou, com ou sem sucesso.
type FinishedJob struct {
	ListingID string
	Failed    bool
	Result    []byte // JSON gravado pelo contêiner
}

// Repository é a fila geocode_jobs e as colunas de localização de listings.
type Repository interface {
	// ListingsToQueue devolve imóveis sem tarefa ou alterados depois da última tarefa.
	ListingsToQueue(ctx context.Context, limit int) ([]ListingAddress, error)
	// QueueJobs cria ou atualiza as tarefas e grava a chave do prédio. Tarefa com o mesmo
	// endereço (mesmo hash) não volta para a fila.
	QueueJobs(ctx context.Context, jobs []Job) error
	// FinishedJobs devolve tarefas terminadas e ainda não aplicadas.
	FinishedJobs(ctx context.Context, limit int) ([]FinishedJob, error)
	// ApplyLocations grava as localizações e marca as tarefas como aplicadas.
	ApplyLocations(ctx context.Context, locs []Location) error
	// RequeueStuck devolve para a fila as tarefas presas em "running" desde antes de t.
	RequeueStuck(ctx context.Context, before time.Time) (int, error)
}

// QualityReader lê as contagens da tela de qualidade.
type QualityReader interface {
	// PrecisionCounts conta os imóveis ativos por UF e precisão.
	PrecisionCounts(ctx context.Context) ([]PrecisionCount, error)
	// QueueCounts conta as tarefas do geocodificador por situação.
	QueueCounts(ctx context.Context) (map[string]int, error)
}

// Clock dá a hora.
type Clock interface {
	Now() time.Time
}
