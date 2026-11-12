package geo

import (
	"context"
	"time"
)

const (
	batchSize = 2000
	// stuckAfter: tarefa em "running" há mais que isso voltou a ser pendente (o contêiner
	// caiu no meio do lote).
	stuckAfter = time.Hour
)

// SyncReport resume uma passada de sincronização.
type SyncReport struct {
	Queued, Applied, Requeued int
}

// Service põe imóveis na fila do geocodificador e aplica os resultados.
type Service struct {
	repo  Repository
	clock Clock
}

// NewService monta o caso de uso.
func NewService(repo Repository, clock Clock) *Service {
	return &Service{repo: repo, clock: clock}
}

// Sync faz uma passada: devolve à fila as tarefas presas, enfileira imóveis novos ou com
// endereço alterado e aplica os resultados prontos. O geocodificador roda à parte e só
// conversa por geocode_jobs.
func (s *Service) Sync(ctx context.Context) (SyncReport, error) {
	var rep SyncReport
	n, err := s.repo.RequeueStuck(ctx, s.clock.Now().Add(-stuckAfter))
	if err != nil {
		return rep, err
	}
	rep.Requeued = n

	for {
		listings, err := s.repo.ListingsToQueue(ctx, batchSize)
		if err != nil {
			return rep, err
		}
		if len(listings) == 0 {
			break
		}
		jobs := make([]Job, len(listings))
		for i, l := range listings {
			jobs[i] = NewJob(l)
		}
		if err := s.repo.QueueJobs(ctx, jobs); err != nil {
			return rep, err
		}
		rep.Queued += len(jobs)
		if len(listings) < batchSize {
			break
		}
	}

	for {
		finished, err := s.repo.FinishedJobs(ctx, batchSize)
		if err != nil {
			return rep, err
		}
		if len(finished) == 0 {
			break
		}
		locs := make([]Location, len(finished))
		for i, f := range finished {
			locs[i] = Locate(f.ListingID, f.Failed, f.Result)
		}
		if err := s.repo.ApplyLocations(ctx, locs); err != nil {
			return rep, err
		}
		rep.Applied += len(locs)
		if len(finished) < batchSize {
			break
		}
	}
	return rep, nil
}
