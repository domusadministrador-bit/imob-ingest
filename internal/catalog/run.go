package catalog

import (
	"errors"
	"time"
)

// Política de coleta (docs/04-dados-caixa.md, seção 2).
const (
	RequestInterval   = 10 * time.Second // entre uma UF e a próxima
	RetryWait         = 30 * time.Second // antes da segunda tentativa de uma UF
	MaxAttemptsPerDay = 2                // por UF, no dia de Brasília
	PauseAfterBlock   = 24 * time.Hour
)

var (
	// ErrBlocked: a Caixa deu sinal de bloqueio. A passada parou na hora.
	ErrBlocked = errors.New("sinal de bloqueio da Caixa: a coleta parou")
	// ErrSuspended: houve bloqueio há menos de 24 horas. Nenhuma requisição foi feita.
	ErrSuspended = errors.New("coleta suspensa por bloqueio recente")
)

// Outcome classifica o resultado de uma requisição.
type Outcome string

const (
	OutcomeValid   Outcome = "valid"
	OutcomeBlocked Outcome = "blocked"
	OutcomeFailed  Outcome = "failed"
)

// FetchResult é o que a porta Fetcher devolve.
type FetchResult struct {
	HTTPStatus int // zero quando não houve resposta
	Body       []byte
	Outcome    Outcome
	ListDate   time.Time // data de geração, quando a lista é válida
	Err        error
}

// Situação de uma tentativa de coleta (collection_runs.status).
const (
	RunOK        = "ok"        // arquivo novo, guardado e aplicado
	RunUnchanged = "unchanged" // arquivo igual a um já guardado
	RunFailed    = "failed"
	RunBlocked   = "blocked"
)

// Run é uma tentativa de coleta de uma UF.
type Run struct {
	UF         string
	StartedAt  time.Time
	FinishedAt time.Time
	Status     string
	HTTPStatus int
	Bytes      int64
	SHA256     string
	ListDate   *time.Time
	Rows       int
	Initial    bool
	Error      string
}

// collected informa se a UF já tem coleta com arquivo aceito entre essas tentativas.
func collected(runs []Run) bool {
	for _, r := range runs {
		if r.Status == RunOK || r.Status == RunUnchanged {
			return true
		}
	}
	return false
}

// failedAllDay informa se houve tentativa e nenhuma deu certo.
func failedAllDay(runs []Run) bool {
	return len(runs) > 0 && !collected(runs)
}

// DayBounds devolve o início e o fim (exclusivo) do dia de t no fuso loc.
func DayBounds(t time.Time, loc *time.Location) (start, end time.Time) {
	local := t.In(loc)
	start = time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, loc)
	return start, start.AddDate(0, 0, 1)
}

// UFResult é o resultado de uma UF numa passada.
type UFResult struct {
	UF     string
	Status string // RunOK, RunUnchanged, RunFailed, RunBlocked, ou "skipped" / "capped"
	Apply  ApplyResult
	Error  string
}

// Situações de uma UF que não chegou a ser pedida.
const (
	UFSkipped = "skipped" // já coletada hoje
	UFCapped  = "capped"  // chegou ao limite de tentativas do dia
)
