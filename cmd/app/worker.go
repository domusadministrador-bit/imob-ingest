package main

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"imob/internal/botinfo"
	"imob/internal/caixa"
	caixahttp "imob/internal/caixa/http"
	"imob/internal/catalog"
	catalogfiles "imob/internal/catalog/files"
	catalogjobs "imob/internal/catalog/jobs"
	catalogpg "imob/internal/catalog/postgres"
	"imob/internal/geo"
	geojobs "imob/internal/geo/jobs"
	geopg "imob/internal/geo/postgres"
	"imob/internal/health"
	healthjobs "imob/internal/health/jobs"
	"imob/internal/platform/clock"
	"imob/internal/platform/db"
	"imob/internal/platform/mail"
)

func workerCommand() command {
	return command{
		name:    "worker",
		summary: "executa as tarefas da fila (River); coleta a lista só com COLLECT_ENABLED=true",
		run:     runWorker,
	}
}

func runWorker(ctx context.Context, e env, _ []string) int {
	pool, err := db.Open(ctx, e.cfg.DatabaseURL)
	if err != nil {
		e.log.Error("banco indisponível", "erro", err)
		return exitError
	}
	defer pool.Close()

	workers := river.NewWorkers()
	river.AddWorker(workers, healthjobs.NewHeartbeatWorker(health.NewService(pool, clock.System{}), e.log))
	river.AddWorker(workers, geojobs.NewSyncWorker(geo.NewService(geopg.NewRepository(pool), clock.System{}), e.log))
	periodic := []*river.PeriodicJob{healthjobs.Periodic(e.cfg.HeartbeatEvery), geojobs.Periodic(2 * time.Minute)}
	queues := map[string]river.QueueConfig{river.QueueDefault: {MaxWorkers: 10}}

	if e.cfg.CollectEnabled {
		collector, err := newCollector(e, pool, caixa.BaseURL)
		if err != nil {
			e.log.Error("coleta ligada, mas não foi possível montá-la", "erro", err)
			return exitError
		}
		river.AddWorker(workers, catalogjobs.NewCollectDailyWorker(collector, e.log))
		river.AddWorker(workers, catalogjobs.NewCollectUFWorker(collector, e.log))
		periodic = append(periodic, catalogjobs.PeriodicDaily(catalogjobs.DailyAt{
			Hour: e.cfg.CollectHour, Minute: e.cfg.CollectMinute, Loc: brasilia()}))
		queues[catalogjobs.Queue] = river.QueueConfig{MaxWorkers: 1}
		e.log.Info("coleta diária ligada", "hora", time.Date(0, 1, 1, e.cfg.CollectHour, e.cfg.CollectMinute, 0, 0, time.UTC).Format("15:04"),
			"pasta", e.cfg.DataDir)
	} else {
		e.log.Info("coleta diária desligada (COLLECT_ENABLED=false)")
	}

	client, err := river.NewClient(riverpgxv5.New(pool), &river.Config{
		Queues:       queues,
		Workers:      workers,
		PeriodicJobs: periodic,
		Logger:       e.log,
	})
	if err != nil {
		e.log.Error("falha ao montar a fila", "erro", err)
		return exitError
	}
	if err := client.Start(ctx); err != nil {
		e.log.Error("falha ao iniciar a fila", "erro", err)
		return exitError
	}
	e.log.Info("worker no ar")

	<-ctx.Done()
	e.log.Info("encerrando o worker")
	stopCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := client.Stop(stopCtx); err != nil {
		e.log.Error("o worker não encerrou a tempo", "erro", err)
		return exitError
	}
	return exitOK
}

// newCollector monta a coleta diária. baseURL vem à parte só para os testes apontarem
// para um servidor local; fora deles, é sempre caixa.BaseURL, sem variável de ambiente.
func newCollector(e env, pool *pgxpool.Pool, baseURL string) (*catalog.Collector, error) {
	bot, err := botinfo.New(e.cfg.BotContact, e.cfg.BotInfoURL)
	if err != nil {
		return nil, err
	}
	raw := catalogfiles.New(e.cfg.DataDir)
	repo := catalogpg.NewRepository(pool)
	fetcher := catalogFetcher{client: caixahttp.NewHTTPClient(), baseURL: baseURL, userAgent: bot.UserAgent()}
	return catalog.NewCollector(catalog.NewService(raw, repo), fetcher, raw, repo, repo, newNotifier(e),
		clock.System{}, caixa.UFs, brasilia()), nil
}

// newNotifier envia os avisos por e-mail quando há SMTP e destinatário; senão, só registra.
func newNotifier(e env) catalog.Notifier {
	if e.cfg.SMTPAddr == "" || len(e.cfg.AlertEmailTo) == 0 {
		return logNotifier{e.log}
	}
	return mailNotifier{
		sender: mail.NewSMTP(e.cfg.SMTPAddr, e.cfg.SMTPUser, e.cfg.SMTPPassword, e.cfg.MailFrom),
		to:     e.cfg.AlertEmailTo,
		log:    e.log,
	}
}

// mailNotifier manda o aviso por e-mail e também registra no log.
type mailNotifier struct {
	sender *mail.SMTP
	to     []string
	log    *slog.Logger
}

func (n mailNotifier) Notify(ctx context.Context, subject, body string) error {
	n.log.Warn("aviso à equipe", "assunto", subject, "para", n.to)
	return n.sender.Send(ctx, n.to, subject, body)
}

// logNotifier só registra o aviso no log; o envio por e-mail entra quando houver SMTP.
type logNotifier struct{ log *slog.Logger }

func (n logNotifier) Notify(_ context.Context, subject, body string) error {
	n.log.Warn("aviso à equipe", "assunto", subject, "texto", body)
	return nil
}

// brasilia é o fuso do "dia" de coleta. O binário embute o banco de fusos (main.go).
func brasilia() *time.Location {
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		panic(err) // time/tzdata está embutido: sem o fuso, o binário foi montado errado
	}
	return loc
}
