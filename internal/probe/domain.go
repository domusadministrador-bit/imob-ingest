// Package probe é o teste de viabilidade de 7 dias (docs/04-dados-caixa.md, seção 5):
// mede se o servidor candidato consegue baixar a lista das 27 UFs todos os dias.
//
// O probe não guarda o arquivo baixado; só registra cada tentativa. O histórico da
// lista continua vindo do coletor.
package probe

import (
	"errors"
	"slices"
	"time"
)

// Política do teste.
const (
	// RequestInterval é a espera entre uma UF e a próxima.
	RequestInterval = 10 * time.Second
	// PauseAfterBlock é por quanto tempo o probe se recusa a rodar depois de um bloqueio.
	PauseAfterBlock = 24 * time.Hour
	// TargetRate é a meta de pares dia × UF válidos.
	TargetRate = 0.95
)

var (
	// ErrBlocked: a Caixa deu sinal de bloqueio. A passada parou na hora.
	ErrBlocked = errors.New("sinal de bloqueio da Caixa: a passada parou")
	// ErrSuspended: houve bloqueio há menos de 24 horas. Nenhuma requisição foi feita.
	ErrSuspended = errors.New("probe suspenso por bloqueio recente")
)

// Outcome classifica o resultado de uma requisição.
type Outcome string

const (
	OutcomeValid   Outcome = "valid"
	OutcomeBlocked Outcome = "blocked"
	OutcomeFailed  Outcome = "failed"
)

// FetchResult é o que a porta ListFetcher devolve para uma requisição.
type FetchResult struct {
	URL         string
	HTTPStatus  int // zero quando não houve resposta
	ContentType string
	Bytes       int64
	Outcome     Outcome
	Err         error
}

// Attempt é uma requisição registrada.
type Attempt struct {
	At          time.Time
	UF          string
	URL         string
	SourceIP    string
	HTTPStatus  int
	Bytes       int64
	ContentType string
	Blocked     bool
	Valid       bool
	Latency     time.Duration
	Error       string
}

// NewAttempt converte o resultado de uma requisição no registro da tentativa.
func NewAttempt(uf, sourceIP string, at time.Time, latency time.Duration, r FetchResult) Attempt {
	a := Attempt{
		At:          at,
		UF:          uf,
		URL:         r.URL,
		SourceIP:    sourceIP,
		HTTPStatus:  r.HTTPStatus,
		Bytes:       r.Bytes,
		ContentType: r.ContentType,
		Blocked:     r.Outcome == OutcomeBlocked,
		Valid:       r.Outcome == OutcomeValid,
		Latency:     max(latency, 0),
	}
	if r.Err != nil && !a.Valid {
		a.Error = r.Err.Error()
	}
	return a
}

// Suspension diz até quando o probe fica suspenso, dado o último bloqueio registrado.
func Suspension(lastBlock time.Time, hasBlock bool, now time.Time) (until time.Time, suspended bool) {
	if !hasBlock {
		return time.Time{}, false
	}
	until = lastBlock.Add(PauseAfterBlock)
	return until, now.Before(until)
}

// Day é a data no horário local do teste (Brasília), no formato AAAA-MM-DD.
func Day(t time.Time, loc *time.Location) string {
	return t.In(loc).Format(time.DateOnly)
}

// DayBounds devolve o início e o fim (exclusivo) do dia de t no fuso loc.
func DayBounds(t time.Time, loc *time.Location) (start, end time.Time) {
	local := t.In(loc)
	start = time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, loc)
	return start, start.AddDate(0, 0, 1)
}

// Pending devolve, na ordem de ufs, as UFs ainda não sondadas no dia.
func Pending(ufs, probedToday []string) []string {
	var out []string
	for _, uf := range ufs {
		if !slices.Contains(probedToday, uf) {
			out = append(out, uf)
		}
	}
	return out
}
