// Package botinfohttp serve a página /robo, que explica o robô e como falar com a equipe.
package botinfohttp

import (
	"bytes"
	_ "embed"
	"html/template"
	"net/http"
	"net/url"
	"strings"

	"imob/internal/botinfo"
)

//go:embed robo.html
var pageHTML string

var page = template.Must(template.New("robo").Parse(pageHTML))

type pageData struct {
	Name, Version, ListURL string
	PerDay                 int
	Interval, Pause        int
	Contact                string
	ContactURL             template.URL
}

// Handler serve a página. A página é montada uma vez, na criação.
type Handler struct {
	body []byte
}

// New monta a página com o contato configurado. Contato vazio mostra "ainda não
// configurado": a página existe mesmo no ambiente de desenvolvimento.
func New(contact string) *Handler {
	contact = strings.TrimSpace(contact)
	data := pageData{
		Name:       botinfo.Name,
		Version:    botinfo.Version,
		ListURL:    botinfo.ListURLPattern,
		PerDay:     botinfo.RequestsPerDay,
		Interval:   int(botinfo.RequestInterval.Seconds()),
		Pause:      int(botinfo.PauseAfterBlock.Hours()),
		Contact:    contact,
		ContactURL: contactLink(contact),
	}
	var buf bytes.Buffer
	if err := page.Execute(&buf, data); err != nil {
		panic(err) // o modelo é fixo e o buffer não falha: erro aqui é bug, como em template.Must
	}
	return &Handler{body: buf.Bytes()}
}

// Register registra GET /robo.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /robo", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=3600")
		w.Write(h.body)
	})
}

// contactLink devolve mailto: para e-mail e a própria URL para endereço http(s).
func contactLink(contact string) template.URL {
	if u, err := url.Parse(contact); err == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Host != "" {
		return template.URL(u.String())
	}
	if strings.Contains(contact, "@") && !strings.ContainsAny(contact, " <>\"'") {
		return template.URL("mailto:" + contact)
	}
	return ""
}
