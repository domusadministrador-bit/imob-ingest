// Package webui serve a SPA (web/) embutida no binário.
//
// Com a tag de build embedspa, embute o build do Vite (dist/, gerado por `make build`).
// Sem ela, serve uma página de aviso: `go test ./...` e `go run` funcionam sem Node.
package webui

import (
	"io/fs"
	"net/http"
	"path"
	"strings"
)

// Handler serve os arquivos da SPA. Caminho sem extensão que não existe devolve o
// index.html, para as rotas do front funcionarem ao recarregar a página. /api/ nunca
// cai aqui: rota de API desconhecida é 404.
func Handler(fsys fs.FS) http.Handler {
	files := http.FileServerFS(fsys)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			http.NotFound(w, r)
			return
		}
		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if name == "" {
			name = "index.html"
		}
		if _, err := fs.Stat(fsys, name); err != nil {
			if path.Ext(name) != "" {
				http.NotFound(w, r) // arquivo que não existe, não rota do front
				return
			}
			w.Header().Set("Cache-Control", "no-cache")
			http.ServeFileFS(w, r, fsys, "index.html")
			return
		}
		if strings.HasPrefix(name, "assets/") {
			// O Vite põe o hash do conteúdo no nome; o arquivo nunca muda.
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "no-cache")
		}
		files.ServeHTTP(w, r)
	})
}
