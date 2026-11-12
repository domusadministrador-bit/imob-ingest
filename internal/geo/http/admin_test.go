package geohttp

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/mock"

	"imob/internal/geo"
	applog "imob/internal/platform/log"
)

func get(t *testing.T, password, sent string, q quality) *httptest.ResponseRecorder {
	t.Helper()
	mux := http.NewServeMux()
	New(password, q, applog.Discard()).Register(mux)
	req := httptest.NewRequest(http.MethodGet, "/admin/geo", nil)
	if sent != "" {
		req.SetBasicAuth("admin", sent)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestGeoAdminWithoutPasswordDoesNotExist(t *testing.T) {
	if rec := get(t, "", "", newMockquality(t)); rec.Code != http.StatusNotFound {
		t.Errorf("sem ADMIN_PASSWORD: %d, esperado 404", rec.Code)
	}
}

func TestGeoAdminAsksForPassword(t *testing.T) {
	if rec := get(t, "segredo", "errada", newMockquality(t)); rec.Code != http.StatusUnauthorized {
		t.Errorf("senha errada: %d, esperado 401", rec.Code)
	}
}

func TestGeoAdminPage(t *testing.T) {
	q := newMockquality(t)
	q.EXPECT().Quality(mock.Anything).Return(geo.BuildQuality([]geo.PrecisionCount{
		{UF: "RJ", Precision: geo.PrecisionNumber, Listings: 7},
		{UF: "RJ", Precision: geo.PrecisionDistrict, Listings: 1},
		{UF: "SP", Precision: geo.PrecisionCity, Listings: 2},
		{UF: "SP", Precision: geo.PrecisionStreet, Listings: 1},
	}, map[string]int{"pending": 12, "failed": 3}), nil).Once()

	rec := get(t, "segredo", "segredo", q)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	body := strings.Join(strings.Fields(rec.Body.String()), " ")
	for _, want := range []string{
		`<td>RJ</td><td class="num">8</td>`, `<td class="num">87,5%</td>`, // acima da meta
		`<td class="num abaixo">33,3%</td>`, // SP abaixo de 70%
		`<td>Brasil</td><td class="num">11</td>`,
		`<td>Na fila</td><td class="num">12</td>`, `<td>Falharam</td><td class="num">3</td>`,
		`<td>Em andamento</td><td class="num">0</td>`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("faltou %q", want)
		}
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Error("a página não pode ir para cache")
	}
}

func TestGeoAdminError(t *testing.T) {
	q := newMockquality(t)
	q.EXPECT().Quality(mock.Anything).Return(geo.Quality{}, errors.New("banco fora")).Once()
	if rec := get(t, "segredo", "segredo", q); rec.Code != http.StatusInternalServerError {
		t.Errorf("status %d, esperado 500", rec.Code)
	}
}

// Termos da seção 6.2 de docs/05-ficha.md que poderiam aparecer num texto como este.
func TestGeoAdminAvoidsForbiddenTerms(t *testing.T) {
	page := strings.ToLower(pageHTML)
	for _, term := range []string{"imóvel seguro", "sem risco", "aprovado", "garantido", "recomendamos", "foi vendido", "score"} {
		if strings.Contains(page, term) {
			t.Errorf("a página usa o termo %q", term)
		}
	}
}
