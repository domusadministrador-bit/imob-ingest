package probe

import (
	"fmt"
	"strings"
	"time"
)

// RenderMarkdown monta o relatório do teste para colar em docs/01-estado.md.
//
// O relatório descreve o que aconteceu. A decisão sobre o servidor é humana.
func RenderMarkdown(s Summary, generatedAt time.Time, loc *time.Location) string {
	var b strings.Builder
	w := func(format string, args ...any) { fmt.Fprintf(&b, format, args...) }

	w("## Teste de viabilidade da coleta\n\n")
	w("Gerado em %s (horário de Brasília).\n\n", generatedAt.In(loc).Format("02/01/2006 15:04"))

	if len(s.Days) == 0 {
		w("Nenhuma tentativa registrada ainda.\n")
		return b.String()
	}

	ips := "não informado"
	if len(s.SourceIPs) > 0 {
		ips = strings.Join(s.SourceIPs, ", ")
	}
	target := "não alcançada"
	if s.MeetsTarget() {
		target = "alcançada"
	}
	firstTwo := "não"
	if s.FirstTwoDaysBelowTarget() {
		firstTwo = "sim"
	}

	w("| Item | Valor |\n| --- | --- |\n")
	w("| Período | %s a %s (%d %s) |\n", brDate(s.Days[0].Day), brDate(s.Days[len(s.Days)-1].Day), len(s.Days), plural(len(s.Days), "dia", "dias"))
	w("| IP de origem | %s |\n", ips)
	w("| Tentativas registradas | %d |\n", s.Attempts)
	w("| Pares dia × UF válidos | %d de %d (%s) |\n", s.ValidPairs, s.TotalPairs, percent(s.Rate()))
	w("| Meta de %s | %s |\n", percent(TargetRate), target)
	w("| Dias 1 e 2 abaixo da meta | %s |\n", firstTwo)
	w("| Bloqueios | %d |\n", len(s.Blocks))
	w("| Latência mediana das tentativas válidas | %s |\n\n", seconds(s.MedianLatency))

	w("### Por dia\n\n")
	w("| Dia | Válidas | Bloqueio | Falha | Não sondadas | Taxa |\n| --- | --- | --- | --- | --- | --- |\n")
	for _, d := range s.Days {
		w("| %s | %d | %d | %d | %d | %s |\n", brDate(d.Day), d.ValidUFs, d.BlockedUFs, d.FailedUFs, d.MissingUFs, percent(d.Rate(len(s.UFs))))
	}

	w("\n### Por UF\n\nDias com lista válida, de %d.\n\n", len(s.Days))
	w("| UF | Dias |\n| --- | --- |\n")
	for _, u := range s.PerUF {
		w("| %s | %d |\n", u.UF, u.ValidDays)
	}

	if len(s.Blocks) > 0 {
		w("\n### Bloqueios\n\n")
		for _, a := range s.Blocks {
			status := "sem resposta"
			if a.HTTPStatus != 0 {
				status = fmt.Sprintf("HTTP %d", a.HTTPStatus)
			}
			w("- %s — %s — %s — %s\n", a.At.In(loc).Format("02/01/2006 15:04"), a.UF, status, a.Error)
		}
	}

	w("\n### Decisão sobre o servidor\n\n")
	w("Este relatório descreve o que aconteceu; a decisão é da equipe e fica registrada em `docs/01-estado.md`.\n")
	w("Se os dias 1 e 2 ficaram abaixo da meta, a regra (`docs/04-dados-caixa.md`, seção 5) é repetir o teste uma única vez em servidor com IP brasileiro.\n")
	return b.String()
}

func brDate(day string) string {
	t, err := time.Parse(time.DateOnly, day)
	if err != nil {
		return day
	}
	return t.Format("02/01/2006")
}

func percent(rate float64) string {
	return strings.Replace(fmt.Sprintf("%.1f%%", rate*100), ".", ",", 1)
}

func seconds(d time.Duration) string {
	if d == 0 {
		return "—"
	}
	return strings.Replace(fmt.Sprintf("%.1f s", d.Seconds()), ".", ",", 1)
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}
