package httpx

import (
	"crypto/subtle"
	"net/http"
	"strings"
)

// RequireToken exige o token de serviço (Authorization: Bearer) nas rotas de dados da API.
// Ficam abertos a saúde do sistema e o contrato (OpenAPI e documentação). Token vazio
// desliga a exigência; a configuração só permite isso fora de produção.
func RequireToken(token string, next http.Handler) http.Handler {
	if token == "" {
		return next
	}
	want := []byte("Bearer " + token)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if needsToken(r.URL.Path) && subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), want) != 1 {
			w.Header().Set("WWW-Authenticate", `Bearer realm="imob"`)
			http.Error(w, "token de serviço ausente ou inválido", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func needsToken(path string) bool {
	rest, ok := strings.CutPrefix(path, Prefix+"/")
	if !ok {
		return false
	}
	for _, open := range []string{"health", "openapi", "docs", "schemas"} {
		if rest == open || strings.HasPrefix(rest, open+".") || strings.HasPrefix(rest, open+"/") {
			return false
		}
	}
	return true
}
