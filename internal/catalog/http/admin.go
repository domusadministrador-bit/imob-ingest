// Package cataloghttp serve a página de administração da coleta, em /admin.
//
// Protegida pela senha do navegador (ADMIN_PASSWORD); sem senha configurada, a página
// não existe. Só converte: chama o caso de uso e monta o HTML.
package cataloghttp

import (
	"context"
	"crypto/subtle"
	_ "embed"
	"html/template"
	"log/slog"
	"net/http"
	"net/url"
	"time"

	"imob/internal/catalog"
)

//go:embed admin.html
var pageHTML string

var statusTexts = map[string]string{
	catalog.RunOK: "lista nova aplicada", catalog.RunUnchanged: "lista igual à anterior",
	catalog.RunFailed: "falhou", catalog.RunBlocked: "BLOQUEIO", "": "nunca coletada",
}

var modeTexts = map[string]string{
	"direct_online": "Venda Direta Online", "online": "Venda Online", "sfi_auction": "Leilão SFI",
	"open_bid": "Licitação Aberta", "other": "Outra",
}

// admin é o que a página precisa do caso de uso.
type admin interface {
	Overview(ctx context.Context) (catalog.Overview, error)
	ValidUF(uf string) bool
}

// retrier põe o "reprocessar" na fila. Nulo quando a coleta está desligada.
type retrier interface {
	EnqueueCollectUF(ctx context.Context, uf string) error
}

// Handler serve o admin.
type Handler struct {
	password string
	admin    admin
	retry    retrier
	log      *slog.Logger
	page     *template.Template
}

// New monta o admin. retry nulo esconde o botão de reprocessar.
func New(password string, a admin, retry retrier, log *slog.Logger, loc *time.Location) *Handler {
	funcs := template.FuncMap{
		"datetime":    func(t *time.Time) string { return t.In(loc).Format("02/01/2006 15:04") },
		"date":        func(t *time.Time) string { return t.Format("02/01/2006") },
		"statusText":  func(s string) string { return statusTexts[s] },
		"statusClass": statusClass,
		"modeText":    func(m string) string { return modeTexts[m] },
	}
	return &Handler{password: password, admin: a, retry: retry, log: log,
		page: template.Must(template.New("admin").Funcs(funcs).Parse(pageHTML))}
}

// Register registra as rotas, só quando há senha configurada.
func (h *Handler) Register(mux *http.ServeMux) {
	if h.password == "" {
		return
	}
	mux.Handle("GET /admin", h.auth(http.HandlerFunc(h.show)))
	mux.Handle("POST /admin/collection/{uf}/retry", h.auth(sameOrigin(http.HandlerFunc(h.requestRetry))))
}

func (h *Handler) show(w http.ResponseWriter, r *http.Request) {
	ov, err := h.admin.Overview(r.Context())
	if err != nil {
		h.log.Error("falha ao montar o admin", "erro", err)
		http.Error(w, "falha ao ler a situação da coleta", http.StatusInternalServerError)
		return
	}
	data := struct {
		catalog.Overview
		CollectEnabled bool
		Requested      string
	}{ov, h.retry != nil, ""}
	if uf := r.URL.Query().Get("pedido"); h.admin.ValidUF(uf) {
		data.Requested = uf
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if err := h.page.Execute(w, data); err != nil {
		h.log.Error("falha ao montar o HTML do admin", "erro", err)
	}
}

func (h *Handler) requestRetry(w http.ResponseWriter, r *http.Request) {
	uf := r.PathValue("uf")
	if h.retry == nil || !h.admin.ValidUF(uf) {
		http.NotFound(w, r)
		return
	}
	if err := h.retry.EnqueueCollectUF(r.Context(), uf); err != nil {
		h.log.Error("falha ao pedir a coleta", "uf", uf, "erro", err)
		http.Error(w, "falha ao pedir a coleta", http.StatusInternalServerError)
		return
	}
	h.log.Info("coleta pedida no admin", "uf", uf)
	http.Redirect(w, r, "/admin?pedido="+url.QueryEscape(uf), http.StatusSeeOther)
}

// auth pede a senha do navegador. O usuário é ignorado; vale a senha.
func (h *Handler) auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, pass, ok := r.BasicAuth()
		if !ok || subtle.ConstantTimeCompare([]byte(pass), []byte(h.password)) != 1 {
			w.Header().Set("WWW-Authenticate", `Basic realm="Imob admin", charset="UTF-8"`)
			http.Error(w, "senha necessária", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// sameOrigin recusa POST vindo de outro site (docs/03-arquitetura.md, seção 6).
func sameOrigin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin == "" {
			origin = r.Header.Get("Referer")
		}
		u, err := url.Parse(origin)
		if origin == "" || err != nil || u.Host != r.Host {
			http.Error(w, "origem não permitida", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func statusClass(s string) string {
	switch s {
	case catalog.RunOK, catalog.RunUnchanged:
		return "ok"
	case catalog.RunFailed, catalog.RunBlocked:
		return "falha"
	}
	return ""
}
