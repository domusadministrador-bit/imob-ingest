package botinfohttp

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func getRobo(t *testing.T, contact string) *httptest.ResponseRecorder {
	t.Helper()
	mux := http.NewServeMux()
	New(contact).Register(mux)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/robo", nil))
	return rec
}

func TestRoboPage(t *testing.T) {
	rec := getRobo(t, "equipe@exemplo.com")
	if rec.Code != http.StatusOK || !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/html") {
		t.Fatalf("GET /robo = %d %s", rec.Code, rec.Header().Get("Content-Type"))
	}
	body := rec.Body.String()
	for _, want := range []string{
		`<a href="mailto:equipe@exemplo.com">equipe@exemplo.com</a>`,
		"27 requisições por dia",
		"10 segundos entre elas",
		"depois de 24 horas",
		"https://venda-imoveis.caixa.gov.br/listaweb/Lista_imoveis_{UF}.csv",
		"<code>ImobBot/0.1</code>",
		"não tem vínculo com a Caixa",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("a página não traz %q", want)
		}
	}
}

func TestRoboPageWithoutContact(t *testing.T) {
	if body := getRobo(t, "").Body.String(); !strings.Contains(body, "Contato ainda não configurado.") {
		t.Errorf("sem contato:\n%s", body)
	}
}

func TestRoboPageContactURLAndEscaping(t *testing.T) {
	if body := getRobo(t, "https://exemplo.com/contato").Body.String(); !strings.Contains(body, `<a href="https://exemplo.com/contato">`) {
		t.Errorf("contato por URL não virou link:\n%s", body)
	}
	body := getRobo(t, `<script>alert(1)</script>`).Body.String()
	if strings.Contains(body, "<script>") || strings.Contains(body, "<a href") {
		t.Errorf("contato não foi escapado:\n%s", body)
	}
}

// Termos da seção 6.2 de docs/05-ficha.md que poderiam aparecer num texto como este.
func TestRoboPageAvoidsForbiddenTerms(t *testing.T) {
	body := strings.ToLower(getRobo(t, "equipe@exemplo.com").Body.String())
	for _, term := range []string{"garantimos", "garantido", "certificado", "aprovado", "imóvel seguro", "recomendamos", "foi vendido"} {
		if strings.Contains(body, term) {
			t.Errorf("a página usa o termo %q", term)
		}
	}
}
