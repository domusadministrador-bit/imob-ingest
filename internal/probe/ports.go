package probe

import (
	"context"
	"time"
)

// ListFetcher faz uma requisição da lista de uma UF à Caixa e classifica a resposta.
// Nunca repete a requisição.
type ListFetcher interface {
	Fetch(ctx context.Context, uf string) FetchResult
}

// Repository guarda e lê as tentativas.
type Repository interface {
	Save(ctx context.Context, a Attempt) error
	// LastBlockAt devolve o horário do bloqueio mais recente; found é falso se nunca houve.
	LastBlockAt(ctx context.Context) (at time.Time, found bool, err error)
	// ProbedUFs devolve as UFs com tentativa registrada no intervalo [from, to).
	ProbedUFs(ctx context.Context, from, to time.Time) ([]string, error)
	// Attempts devolve todas as tentativas, da mais antiga para a mais nova.
	Attempts(ctx context.Context) ([]Attempt, error)
}

// Clock dá a hora e espera entre as requisições.
type Clock interface {
	Now() time.Time
	Sleep(ctx context.Context, d time.Duration) error
}
