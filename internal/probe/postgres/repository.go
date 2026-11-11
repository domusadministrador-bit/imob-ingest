// Package postgres guarda as tentativas do probe no banco, pelo código do sqlc.
//
// Só traduz: linhas do banco (db/sqlc) de um lado, tipos do domínio (probe) do outro.
package postgres

import (
	"context"
	"errors"
	"net/netip"
	"time"

	"github.com/jackc/pgx/v5"

	"imob/db/sqlc"
	"imob/internal/probe"
)

// Repository implementa probe.Repository.
type Repository struct {
	q sqlc.Querier
}

// NewRepository monta o repositório sobre as consultas do sqlc.
func NewRepository(q sqlc.Querier) *Repository {
	return &Repository{q: q}
}

// Save registra uma tentativa.
func (r *Repository) Save(ctx context.Context, a probe.Attempt) error {
	return r.q.CreateProbeRequest(ctx, sqlc.CreateProbeRequestParams{
		RequestedAt: a.At,
		Uf:          a.UF,
		Url:         a.URL,
		SourceIp:    parseIP(a.SourceIP),
		HttpStatus:  nonZero(int32(a.HTTPStatus)),
		Bytes:       a.Bytes,
		ContentType: nonEmpty(a.ContentType),
		Blocked:     a.Blocked,
		Valid:       a.Valid,
		LatencyMs:   int32(a.Latency.Milliseconds()),
		Error:       nonEmpty(a.Error),
	})
}

// LastBlockAt devolve o horário do bloqueio mais recente.
func (r *Repository) LastBlockAt(ctx context.Context) (time.Time, bool, error) {
	at, err := r.q.GetLastProbeBlock(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, false, nil
	}
	if err != nil {
		return time.Time{}, false, err
	}
	return at.UTC(), true, nil
}

// ProbedUFs devolve as UFs com tentativa no intervalo [from, to).
func (r *Repository) ProbedUFs(ctx context.Context, from, to time.Time) ([]string, error) {
	return r.q.ListProbedUFs(ctx, sqlc.ListProbedUFsParams{FromTime: from, ToTime: to})
}

// Attempts devolve todas as tentativas, da mais antiga para a mais nova.
func (r *Repository) Attempts(ctx context.Context) ([]probe.Attempt, error) {
	rows, err := r.q.ListProbeRequests(ctx)
	if err != nil {
		return nil, err
	}
	attempts := make([]probe.Attempt, 0, len(rows))
	for _, row := range rows {
		a := probe.Attempt{
			At:          row.RequestedAt.UTC(),
			UF:          row.Uf,
			URL:         row.Url,
			Bytes:       row.Bytes,
			ContentType: deref(row.ContentType),
			Blocked:     row.Blocked,
			Valid:       row.Valid,
			Latency:     time.Duration(row.LatencyMs) * time.Millisecond,
			Error:       deref(row.Error),
		}
		if row.SourceIp != nil {
			a.SourceIP = row.SourceIp.String()
		}
		if row.HttpStatus != nil {
			a.HTTPStatus = int(*row.HttpStatus)
		}
		attempts = append(attempts, a)
	}
	return attempts, nil
}

func parseIP(s string) *netip.Addr {
	addr, err := netip.ParseAddr(s)
	if err != nil {
		return nil // vazio ou inválido; a configuração já recusa IP inválido
	}
	return &addr
}

func nonZero(v int32) *int32 {
	if v == 0 {
		return nil
	}
	return &v
}

func nonEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
