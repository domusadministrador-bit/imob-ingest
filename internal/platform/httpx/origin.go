package httpx

import (
	"net/http"
	"net/url"
	"strings"
)

// SameOriginWrites recusa escrita na API vinda de outro site: POST, PUT, PATCH e DELETE
// com cabeçalho Origin de outro endereço (docs/03-arquitetura.md, seção 6). Navegadores
// sempre mandam Origin nesses pedidos; clientes sem navegador não levam o cookie de outro
// site, então pedidos sem Origin passam. O cookie SameSite=Lax é a segunda barreira.
func SameOriginWrites(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isWrite(r.Method) && strings.HasPrefix(r.URL.Path, Prefix+"/") {
			if origin := r.Header.Get("Origin"); origin != "" {
				u, err := url.Parse(origin)
				if err != nil || u.Host != r.Host {
					http.Error(w, "origem não permitida", http.StatusForbidden)
					return
				}
			}
		}
		next.ServeHTTP(w, r)
	})
}

func isWrite(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	}
	return false
}
