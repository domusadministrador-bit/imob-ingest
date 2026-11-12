package catalog

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// Collector é o caso de uso da coleta diária: baixa a lista de cada UF, guarda o arquivo
// bruto e aplica ao catálogo. Segue a política da seção 2 do doc 04: 10 s entre UFs, no
// máximo 2 tentativas por UF por dia, parada total no primeiro bloqueio e suspensão de
// 24 horas.
type Collector struct {
	apply  FileApplier
	fetch  Fetcher
	raw    RawStore
	repo   Repository
	runs   RunRepository
	notify Notifier
	clock  Clock
	ufs    []string
	loc    *time.Location
}

// NewCollector monta a coleta. ufs é a lista completa, na ordem de coleta; loc é o fuso
// do "dia" de coleta (Brasília).
func NewCollector(apply FileApplier, fetch Fetcher, raw RawStore, repo Repository, runs RunRepository,
	notify Notifier, clock Clock, ufs []string, loc *time.Location) *Collector {
	return &Collector{apply: apply, fetch: fetch, raw: raw, repo: repo, runs: runs, notify: notify,
		clock: clock, ufs: ufs, loc: loc}
}

// RunDaily é a passada diária pelas 27 UFs. No fim, avisa a equipe das UFs que falharam
// dois dias seguidos.
func (c *Collector) RunDaily(ctx context.Context) ([]UFResult, error) {
	results, err := c.run(ctx, c.ufs)
	if err == nil {
		err = c.notifyRepeatedFailures(ctx, results)
	}
	return results, err
}

// RunUF coleta uma UF só: é o "reprocessar" do admin. Respeita o limite do dia e o
// disjuntor como a passada diária.
func (c *Collector) RunUF(ctx context.Context, uf string) ([]UFResult, error) {
	return c.run(ctx, []string{uf})
}

func (c *Collector) run(ctx context.Context, ufs []string) ([]UFResult, error) {
	if err := c.checkBreaker(ctx); err != nil {
		return nil, err
	}
	dayStart, dayEnd := DayBounds(c.clock.Now(), c.loc)
	var results []UFResult
	requested := false
	for _, uf := range ufs {
		runs, err := c.runs.RunsBetween(ctx, uf, dayStart, dayEnd)
		if err != nil {
			return results, err
		}
		if collected(runs) {
			results = append(results, UFResult{UF: uf, Status: UFSkipped})
			continue
		}
		attempts := len(runs)
		var res UFResult
		for attempts < MaxAttemptsPerDay {
			wait := RequestInterval
			if res.Status == RunFailed {
				wait = RetryWait
			}
			if requested {
				if err := c.clock.Sleep(ctx, wait); err != nil {
					return results, err
				}
			}
			requested = true
			attempts++
			if res, err = c.attempt(ctx, uf); err != nil {
				return results, err
			}
			if res.Status == RunBlocked {
				results = append(results, res)
				c.notifyBlock(ctx, res)
				return results, fmt.Errorf("%w em %s", ErrBlocked, uf)
			}
			if res.Status != RunFailed {
				break
			}
		}
		if res.Status == "" {
			res = UFResult{UF: uf, Status: UFCapped}
		}
		results = append(results, res)
	}
	return results, nil
}

// checkBreaker recusa coletar com bloqueio nas últimas 24 horas, visto pela coleta, pelo
// probe ou pelo coletor mínimo: todos saem do mesmo IP.
func (c *Collector) checkBreaker(ctx context.Context) error {
	now := c.clock.Now()
	last, found, err := c.runs.LastBlockAt(ctx)
	if err != nil {
		return err
	}
	if found && now.Before(last.Add(PauseAfterBlock)) {
		return fmt.Errorf("%w até %s", ErrSuspended, last.Add(PauseAfterBlock).In(c.loc).Format("02/01/2006 15:04"))
	}
	until, blocked, err := c.raw.CollectorBlockedUntil(ctx, now)
	if err != nil {
		return err
	}
	if blocked {
		return fmt.Errorf("%w pelo coletor mínimo até %s", ErrSuspended, until.In(c.loc).Format("02/01/2006 15:04"))
	}
	return nil
}

// attempt faz uma requisição, registra a tentativa e, com lista válida, guarda e aplica.
func (c *Collector) attempt(ctx context.Context, uf string) (UFResult, error) {
	started := c.clock.Now()
	fetched := c.fetch.Fetch(ctx, uf)
	if err := ctx.Err(); err != nil {
		return UFResult{}, err // interrompido por nós, não pela Caixa: não registra
	}
	run := Run{UF: uf, StartedAt: started, HTTPStatus: fetched.HTTPStatus, Bytes: int64(len(fetched.Body))}
	res := UFResult{UF: uf}

	switch fetched.Outcome {
	case OutcomeBlocked:
		run.Status = RunBlocked
	case OutcomeValid:
		run.Status = RunUnchanged
		if err := c.store(ctx, uf, started, fetched, &run, &res); err != nil {
			run.Status = RunFailed
			run.Error = err.Error()
		}
	default:
		run.Status = RunFailed
	}
	if run.Error == "" && fetched.Err != nil && run.Status != RunOK && run.Status != RunUnchanged {
		run.Error = fetched.Err.Error()
	}
	run.FinishedAt = c.clock.Now()
	if err := c.runs.RecordRun(ctx, run); err != nil {
		return UFResult{}, err
	}
	res.Status, res.Error = run.Status, run.Error
	return res, nil
}

// store guarda o arquivo, registra em source_files e aplica ao catálogo. Aplica mesmo
// quando o arquivo já existia: se a última tentativa falhou ao aplicar, esta conclui.
func (c *Collector) store(ctx context.Context, uf string, started time.Time, fetched FetchResult, run *Run, res *UFResult) error {
	file, created, err := c.raw.Save(ctx, uf, fetched.ListDate, fetched.Body)
	if err != nil {
		return fmt.Errorf("guardar o arquivo: %w", err)
	}
	file.CollectedAt = started
	if err := c.repo.RegisterSourceFile(ctx, file); err != nil {
		return fmt.Errorf("registrar o arquivo: %w", err)
	}
	applied, err := c.apply.ApplyFile(ctx, file)
	if err != nil {
		return fmt.Errorf("aplicar ao catálogo: %w", err)
	}
	if created {
		run.Status = RunOK
	}
	listDate := fetched.ListDate
	run.SHA256, run.ListDate, run.Rows, run.Initial = file.SHA256, &listDate, applied.Rows, applied.Initial
	res.Apply = applied
	return nil
}

func (c *Collector) notifyBlock(ctx context.Context, res UFResult) {
	body := fmt.Sprintf("A Caixa deu sinal de bloqueio na coleta de %s em %s (%s).\n\n"+
		"A coleta parou e fica suspensa por 24 horas. Não tente de novo hoje, não troque de rede e não mude o robô.\n"+
		"Veja docs/04-dados-caixa.md, seção 2.\n", res.UF, c.clock.Now().In(c.loc).Format("02/01/2006 15:04"), res.Error)
	// Falha ao avisar não desfaz a parada: o bloqueio já está registrado em collection_runs.
	_ = c.notify.Notify(ctx, "Imob: bloqueio da Caixa na coleta de "+res.UF, body)
}

// notifyRepeatedFailures manda um resumo com as UFs que falharam hoje e ontem.
func (c *Collector) notifyRepeatedFailures(ctx context.Context, results []UFResult) error {
	yesterdayStart, yesterdayEnd := DayBounds(c.clock.Now().In(c.loc).AddDate(0, 0, -1), c.loc)
	var failed []string
	for _, r := range results {
		if r.Status != RunFailed && r.Status != UFCapped {
			continue
		}
		runs, err := c.runs.RunsBetween(ctx, r.UF, yesterdayStart, yesterdayEnd)
		if err != nil {
			return err
		}
		if failedAllDay(runs) {
			failed = append(failed, fmt.Sprintf("- %s: %s", r.UF, r.Error))
		}
	}
	if len(failed) == 0 {
		return nil
	}
	body := "Estas UFs falharam na coleta de hoje e na de ontem:\n\n" + strings.Join(failed, "\n") +
		"\n\nO admin mostra os detalhes e permite reprocessar.\n"
	return c.notify.Notify(ctx, fmt.Sprintf("Imob: %d UF(s) com falha na coleta dois dias seguidos", len(failed)), body)
}
