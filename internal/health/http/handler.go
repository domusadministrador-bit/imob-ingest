// Package healthhttp expõe a verificação de saúde por HTTP.
//
// Só converte: chama health.Service.Check e traduz o relatório para a resposta.
package healthhttp

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"imob/internal/health"
)

// checker é o que este adaptador precisa do caso de uso.
type checker interface {
	Check(ctx context.Context) health.Report
}

// Handler atende as rotas de saúde.
type Handler struct {
	svc checker
	log *slog.Logger
}

// New monta o adaptador.
func New(svc checker, log *slog.Logger) *Handler {
	return &Handler{svc: svc, log: log}
}

// HealthBody é a resposta de GET /api/v1/health. Tipo da API, separado do domínio.
type HealthBody struct {
	Status    string    `json:"status" enum:"ok,down" doc:"Situação geral"`
	Database  string    `json:"database" enum:"ok,down" doc:"Situação do banco de dados"`
	CheckedAt time.Time `json:"checked_at" doc:"Momento da verificação, em UTC"`
}

type healthOutput struct {
	Body HealthBody
}

// Register registra GET /health no grupo da API.
func (h *Handler) Register(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "get-health",
		Method:      http.MethodGet,
		Path:        "/health",
		Summary:     "Situação do sistema",
		Description: "Responde sempre 200; o campo status diz se o sistema está pronto.",
		Tags:        []string{"sistema"},
	}, func(ctx context.Context, _ *struct{}) (*healthOutput, error) {
		report := h.check(ctx)
		return &healthOutput{Body: HealthBody{
			Status:    string(report.Status),
			Database:  string(report.Database),
			CheckedAt: report.CheckedAt,
		}}, nil
	})
}

// Probes registra as sondas do orquestrador, fora da API:
// /healthz (o processo está vivo) e /readyz (pronto para receber tráfego).
func (h *Handler) Probes(mux *http.ServeMux) {
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		writeText(w, http.StatusOK, "ok\n")
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		if h.check(r.Context()).Ready() {
			writeText(w, http.StatusOK, "ok\n")
			return
		}
		writeText(w, http.StatusServiceUnavailable, "indisponível\n")
	})
}

func (h *Handler) check(ctx context.Context) health.Report {
	report := h.svc.Check(ctx)
	if !report.Ready() {
		h.log.Warn("verificação de saúde falhou", "banco", report.Database, "erro", report.Err)
	}
	return report
}

func writeText(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	io.WriteString(w, body)
}
