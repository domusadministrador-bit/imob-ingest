package probe

import (
	"slices"
	"sort"
	"time"
)

// Summary é o resultado do teste, calculado a partir das tentativas registradas.
//
// A taxa é: pares dia × UF válidos ÷ (dias do teste × número de UFs). Os dias vão do
// primeiro ao último dia com tentativa, inclusive. UF não sondada num dia (por bloqueio,
// suspensão ou agendamento que não rodou) conta como inválida; do contrário, um bloqueio
// no meio da passada melhoraria o resultado.
type Summary struct {
	UFs        []string
	Days       []DaySummary
	PerUF      []UFSummary
	Blocks     []Attempt
	SourceIPs  []string
	Attempts   int
	ValidPairs int
	TotalPairs int
	// MedianLatency das tentativas válidas.
	MedianLatency time.Duration
}

// DaySummary é a linha de um dia.
type DaySummary struct {
	Day        string // AAAA-MM-DD, horário de Brasília
	ValidUFs   int
	BlockedUFs int
	FailedUFs  int // sondadas, sem nenhuma tentativa válida nem bloqueio
	MissingUFs int // não sondadas
}

// UFSummary é a linha de uma UF.
type UFSummary struct {
	UF        string
	ValidDays int
}

// Rate devolve a taxa de pares válidos; zero quando não há dias.
func (s Summary) Rate() float64 {
	if s.TotalPairs == 0 {
		return 0
	}
	return float64(s.ValidPairs) / float64(s.TotalPairs)
}

// MeetsTarget informa se a taxa alcançou a meta de 95%.
func (s Summary) MeetsTarget() bool { return s.TotalPairs > 0 && s.Rate() >= TargetRate }

// Rate do dia.
func (d DaySummary) Rate(totalUFs int) float64 {
	if totalUFs == 0 {
		return 0
	}
	return float64(d.ValidUFs) / float64(totalUFs)
}

// FirstTwoDaysBelowTarget aplica a regra do doc: se os dias 1 e 2 ficarem abaixo da
// meta, repete-se o teste uma única vez em servidor com IP brasileiro.
func (s Summary) FirstTwoDaysBelowTarget() bool {
	if len(s.Days) < 2 {
		return false
	}
	n := len(s.UFs)
	return s.Days[0].Rate(n) < TargetRate && s.Days[1].Rate(n) < TargetRate
}

// Summarize calcula o resultado. ufs é a lista completa de UFs do teste.
func Summarize(attempts []Attempt, ufs []string, loc *time.Location) Summary {
	s := Summary{UFs: slices.Clone(ufs), Attempts: len(attempts)}
	if len(attempts) == 0 {
		return s
	}

	type pair struct{ day, uf string }
	type state struct{ probed, valid, blocked bool }
	pairs := map[pair]*state{}
	ips := map[string]bool{}
	var latencies []time.Duration
	first, last := attempts[0].At, attempts[0].At

	for _, a := range attempts {
		if a.At.Before(first) {
			first = a.At
		}
		if a.At.After(last) {
			last = a.At
		}
		key := pair{Day(a.At, loc), a.UF}
		st := pairs[key]
		if st == nil {
			st = &state{}
			pairs[key] = st
		}
		st.probed = true
		st.valid = st.valid || a.Valid
		st.blocked = st.blocked || a.Blocked
		if a.Blocked {
			s.Blocks = append(s.Blocks, a)
		}
		if a.Valid {
			latencies = append(latencies, a.Latency)
		}
		if a.SourceIP != "" {
			ips[a.SourceIP] = true
		}
	}

	validDays := map[string]int{}
	for day := range calendarDays(first, last, loc) {
		ds := DaySummary{Day: day}
		for _, uf := range ufs {
			st := pairs[pair{day, uf}]
			switch {
			case st == nil:
				ds.MissingUFs++
			case st.valid:
				ds.ValidUFs++
				validDays[uf]++
			case st.blocked:
				ds.BlockedUFs++
			default:
				ds.FailedUFs++
			}
		}
		s.Days = append(s.Days, ds)
		s.ValidPairs += ds.ValidUFs
	}
	s.TotalPairs = len(s.Days) * len(ufs)

	for _, uf := range ufs {
		s.PerUF = append(s.PerUF, UFSummary{UF: uf, ValidDays: validDays[uf]})
	}
	for ip := range ips {
		s.SourceIPs = append(s.SourceIPs, ip)
	}
	sort.Strings(s.SourceIPs)
	sort.Slice(s.Blocks, func(i, j int) bool { return s.Blocks[i].At.Before(s.Blocks[j].At) })
	s.MedianLatency = median(latencies)
	return s
}

// calendarDays percorre os dias de first a last, inclusive, no fuso loc.
func calendarDays(first, last time.Time, loc *time.Location) func(yield func(string) bool) {
	return func(yield func(string) bool) {
		day, _ := DayBounds(first, loc)
		end := Day(last, loc)
		for {
			d := Day(day, loc)
			if !yield(d) || d >= end {
				return
			}
			day = day.AddDate(0, 0, 1)
		}
	}
}

func median(values []time.Duration) time.Duration {
	if len(values) == 0 {
		return 0
	}
	sorted := slices.Clone(values)
	slices.Sort(sorted)
	mid := len(sorted) / 2
	if len(sorted)%2 == 1 {
		return sorted[mid]
	}
	return (sorted[mid-1] + sorted[mid]) / 2
}
