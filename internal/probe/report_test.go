package probe

import (
	"strings"
	"testing"
	"time"
)

func TestRenderMarkdown(t *testing.T) {
	loc := brasilia(t)
	attempts := fullDays(7, threeUFs)
	attempts = append(attempts, blocked(8, "AC"))
	s := Summarize(attempts, threeUFs, loc)
	out := RenderMarkdown(s, time.Date(2026, 11, 19, 12, 0, 0, 0, time.UTC), loc)

	for _, want := range []string{
		"Gerado em 19/11/2026 09:00",
		"| Período | 12/11/2026 a 19/11/2026 (8 dias) |",
		"| IP de origem | 203.0.113.7 |",
		"| Pares dia × UF válidos | 21 de 24 (87,5%) |",
		"| Meta de 95,0% | não alcançada |",
		"| Dias 1 e 2 abaixo da meta | não |",
		"| Bloqueios | 1 |",
		"| Latência mediana das tentativas válidas | 1,0 s |",
		"| 19/11/2026 | 0 | 1 | 0 | 2 | 0,0% |",
		"| AC | 7 |",
		"- 19/11/2026 03:30 — AC — HTTP 302 — bloqueio",
		"a decisão é da equipe",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("relatório sem %q\n\n%s", want, out)
		}
	}
}

func TestRenderMarkdownMeetsTarget(t *testing.T) {
	loc := brasilia(t)
	out := RenderMarkdown(Summarize(fullDays(7, threeUFs), threeUFs, loc), time.Now(), loc)
	if !strings.Contains(out, "| Meta de 95,0% | alcançada |") || strings.Contains(out, "### Bloqueios") {
		t.Errorf("relatório de semana perfeita:\n%s", out)
	}
}

func TestRenderMarkdownEmpty(t *testing.T) {
	loc := brasilia(t)
	out := RenderMarkdown(Summarize(nil, threeUFs, loc), time.Now(), loc)
	if !strings.Contains(out, "Nenhuma tentativa registrada ainda.") {
		t.Errorf("relatório vazio:\n%s", out)
	}
}

// O relatório descreve; nunca aprova o servidor nem garante nada (docs/05-ficha.md, 6.2).
func TestRenderMarkdownAvoidsJudgement(t *testing.T) {
	loc := brasilia(t)
	out := strings.ToLower(RenderMarkdown(Summarize(fullDays(7, threeUFs), threeUFs, loc), time.Now(), loc))
	for _, term := range []string{"aprovado", "garantido", "garantimos", "seguro", "recomendamos"} {
		if strings.Contains(out, term) {
			t.Errorf("o relatório usa o termo %q", term)
		}
	}
}
