package probe

import (
	"fmt"
	"testing"
	"time"
)

var threeUFs = []string{"AC", "AL", "AM"}

// at devolve um instante no dia d (1 = 12/11/2026) às 03:00 de Brasília, mais m minutos.
func at(d, m int) time.Time {
	return time.Date(2026, 11, 11+d, 6, m, 0, 0, time.UTC)
}

func valid(d int, uf string) Attempt {
	return Attempt{At: at(d, len(uf)), UF: uf, Valid: true, Latency: time.Second, SourceIP: "203.0.113.7"}
}

func blocked(d int, uf string) Attempt {
	return Attempt{At: at(d, 30), UF: uf, Blocked: true, HTTPStatus: 302, Error: "bloqueio"}
}

func failed(d int, uf string) Attempt {
	return Attempt{At: at(d, 1), UF: uf, HTTPStatus: 502, Error: "HTTP 502"}
}

func fullDays(days int, ufs []string) []Attempt {
	var out []Attempt
	for d := 1; d <= days; d++ {
		for _, uf := range ufs {
			out = append(out, valid(d, uf))
		}
	}
	return out
}

func TestSummarizePerfectWeek(t *testing.T) {
	s := Summarize(fullDays(7, threeUFs), threeUFs, brasilia(t))
	if len(s.Days) != 7 || s.ValidPairs != 21 || s.TotalPairs != 21 || s.Rate() != 1 || !s.MeetsTarget() {
		t.Errorf("semana perfeita: dias %d, pares %d/%d, taxa %v", len(s.Days), s.ValidPairs, s.TotalPairs, s.Rate())
	}
	if s.FirstTwoDaysBelowTarget() || len(s.Blocks) != 0 {
		t.Errorf("semana perfeita não deveria ter alerta: %+v", s)
	}
	if len(s.SourceIPs) != 1 || s.SourceIPs[0] != "203.0.113.7" {
		t.Errorf("IPs = %v", s.SourceIPs)
	}
	for _, u := range s.PerUF {
		if u.ValidDays != 7 {
			t.Errorf("%s: %d dias válidos, esperado 7", u.UF, u.ValidDays)
		}
	}
}

// Um bloqueio no meio da passada deixa UFs sem sondagem; elas contam como inválidas.
func TestSummarizeBlockLeavesMissingUFsInvalid(t *testing.T) {
	attempts := fullDays(7, threeUFs)
	// Dia 2: AC válida, AL bloqueada, AM não sondada.
	var day2 []Attempt
	for _, a := range attempts {
		if Day(a.At, brasilia(t)) != "2026-11-13" {
			day2 = append(day2, a)
		}
	}
	day2 = append(day2, valid(2, "AC"), blocked(2, "AL"))

	s := Summarize(day2, threeUFs, brasilia(t))
	if s.ValidPairs != 19 || s.TotalPairs != 21 {
		t.Errorf("pares = %d/%d, esperado 19/21", s.ValidPairs, s.TotalPairs)
	}
	if s.MeetsTarget() {
		t.Errorf("taxa %v não alcança a meta de 95%%", s.Rate())
	}
	d := s.Days[1]
	if d.ValidUFs != 1 || d.BlockedUFs != 1 || d.MissingUFs != 1 || d.FailedUFs != 0 {
		t.Errorf("dia 2 = %+v", d)
	}
	if len(s.Blocks) != 1 || s.Blocks[0].UF != "AL" {
		t.Errorf("bloqueios = %+v", s.Blocks)
	}
}

// O exemplo da revisão do plano: com "pares tentados" como denominador, um bloqueio na
// 21ª UF daria 20 de 21 (95,2%) e passaria. Com dias × 27, dá 20 de 27.
func TestSummarizeDenominatorIsDaysTimesAllUFs(t *testing.T) {
	ufs := make([]string, 27)
	var attempts []Attempt
	for i := range ufs {
		ufs[i] = fmt.Sprintf("U%c", 'A'+i)
	}
	for _, uf := range ufs[:20] {
		attempts = append(attempts, valid(1, uf))
	}
	attempts = append(attempts, blocked(1, ufs[20]))

	s := Summarize(attempts, ufs, brasilia(t))
	if s.ValidPairs != 20 || s.TotalPairs != 27 || s.MeetsTarget() {
		t.Errorf("pares = %d/%d, meta = %v; esperado 20/27 sem meta", s.ValidPairs, s.TotalPairs, s.MeetsTarget())
	}
}

func TestSummarizeDayWithoutRunCountsAsMissing(t *testing.T) {
	attempts := append(fullDays(1, threeUFs), valid(3, "AC"), valid(3, "AL"), valid(3, "AM"))
	s := Summarize(attempts, threeUFs, brasilia(t))
	if len(s.Days) != 3 || s.Days[1].MissingUFs != 3 || s.TotalPairs != 9 || s.ValidPairs != 6 {
		t.Errorf("dias = %+v, pares %d/%d", s.Days, s.ValidPairs, s.TotalPairs)
	}
}

func TestSummarizeFailureThenSuccessSameDayIsValid(t *testing.T) {
	attempts := []Attempt{failed(1, "AC"), valid(1, "AC"), failed(1, "AL"), valid(1, "AM")}
	s := Summarize(attempts, threeUFs, brasilia(t))
	d := s.Days[0]
	if d.ValidUFs != 2 || d.FailedUFs != 1 || d.MissingUFs != 0 {
		t.Errorf("dia = %+v", d)
	}
}

func TestSummarizeGroupsByBrasiliaDay(t *testing.T) {
	// 23:50 de 12/11 em Brasília é 02:50 UTC de 13/11.
	late := Attempt{At: time.Date(2026, 11, 13, 2, 50, 0, 0, time.UTC), UF: "AC", Valid: true}
	early := Attempt{At: time.Date(2026, 11, 12, 6, 0, 0, 0, time.UTC), UF: "AL", Valid: true}
	s := Summarize([]Attempt{late, early}, threeUFs, brasilia(t))
	if len(s.Days) != 1 || s.Days[0].Day != "2026-11-12" || s.Days[0].ValidUFs != 2 {
		t.Errorf("dias = %+v", s.Days)
	}
}

func TestFirstTwoDaysBelowTarget(t *testing.T) {
	bad := []Attempt{valid(1, "AC"), valid(2, "AC")} // 1 de 3 em cada dia
	if !Summarize(bad, threeUFs, brasilia(t)).FirstTwoDaysBelowTarget() {
		t.Error("dias 1 e 2 com 33% deveriam acusar")
	}
	oneBad := append(fullDays(1, threeUFs), valid(2, "AC"))
	if Summarize(oneBad, threeUFs, brasilia(t)).FirstTwoDaysBelowTarget() {
		t.Error("só o dia 2 abaixo da meta não aciona a regra")
	}
	if Summarize(fullDays(1, threeUFs)[:1], threeUFs, brasilia(t)).FirstTwoDaysBelowTarget() {
		t.Error("com um dia só, a regra não se aplica")
	}
}

func TestSummarizeEmpty(t *testing.T) {
	s := Summarize(nil, threeUFs, brasilia(t))
	if s.TotalPairs != 0 || s.Rate() != 0 || s.MeetsTarget() || len(s.Days) != 0 {
		t.Errorf("vazio = %+v", s)
	}
}

func TestMedianLatency(t *testing.T) {
	mk := func(ds ...time.Duration) []Attempt {
		var out []Attempt
		for i, d := range ds {
			out = append(out, Attempt{At: at(1, i), UF: "AC", Valid: true, Latency: d})
		}
		return out
	}
	loc := brasilia(t)
	if got := Summarize(mk(3*time.Second, time.Second, 2*time.Second), threeUFs, loc).MedianLatency; got != 2*time.Second {
		t.Errorf("mediana ímpar = %v", got)
	}
	if got := Summarize(mk(time.Second, 3*time.Second), threeUFs, loc).MedianLatency; got != 2*time.Second {
		t.Errorf("mediana par = %v", got)
	}
}
