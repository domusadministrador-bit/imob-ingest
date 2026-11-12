// Package geohttp serve a tela de qualidade da localização, em /admin/geo.
//
// Usa a mesma senha do /admin (ADMIN_PASSWORD); sem senha, a página não existe. Só
// converte: chama o caso de uso e monta o HTML.
package geohttp

import (
	"context"
	_ "embed"
	"html/template"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"imob/internal/geo"
	"imob/internal/platform/httpx"
)

//go:embed admin.html
var pageHTML string

// levels são as colunas da tabela, da precisão melhor para a pior.
var levels = []struct{ Key, Label string }{
	{geo.PrecisionNumber, "Número"}, {geo.PrecisionNumberApprox, "Número aprox."}, {geo.PrecisionStreet, "Rua"},
	{geo.PrecisionDistrict, "Bairro"}, {geo.PrecisionCity, "Cidade"}, {geo.PrecisionNone, "Sem local"},
}

// queue são as situações da fila do geocodificador, na ordem do fluxo.
var queue = []struct{ Key, Label string }{
	{"pending", "Na fila"}, {"running", "Em andamento"}, {"done", "Concluídas"}, {"failed", "Falharam"},
}

// quality é o que a página precisa do caso de uso.
type quality interface {
	Quality(ctx context.Context) (geo.Quality, error)
}

// Handler serve a tela.
type Handler struct {
	password string
	quality  quality
	log      *slog.Logger
	page     *template.Template
}

// New monta a tela.
func New(password string, q quality, log *slog.Logger) *Handler {
	funcs := template.FuncMap{"percent": percent}
	return &Handler{password: password, quality: q, log: log,
		page: template.Must(template.New("geo").Funcs(funcs).Parse(pageHTML))}
}

// Register registra a rota, só quando há senha configurada.
func (h *Handler) Register(mux *http.ServeMux) {
	if h.password == "" {
		return
	}
	mux.Handle("GET /admin/geo", httpx.AdminAuth(h.password, http.HandlerFunc(h.show)))
}

func (h *Handler) show(w http.ResponseWriter, r *http.Request) {
	q, err := h.quality.Quality(r.Context())
	if err != nil {
		h.log.Error("falha ao montar a qualidade da localização", "erro", err)
		http.Error(w, "falha ao ler a qualidade da localização", http.StatusInternalServerError)
		return
	}
	data := struct {
		geo.Quality
		Levels, Steps any
	}{q, levels, queue}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if err := h.page.Execute(w, data); err != nil {
		h.log.Error("falha ao montar o HTML da qualidade da localização", "erro", err)
	}
}

// percent escreve 87.5 como "87,5%".
func percent(v float64) string {
	return strings.Replace(strconv.FormatFloat(v, 'f', 1, 64), ".", ",", 1) + "%"
}
