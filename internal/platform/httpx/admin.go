package httpx

import (
	"crypto/subtle"
	"net/http"
)

// AdminAuth pede a senha do navegador (ADMIN_PASSWORD) às páginas de administração.
// O usuário é ignorado; vale a senha. Quem registra a página não a registra quando a
// senha está vazia.
func AdminAuth(password string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, pass, ok := r.BasicAuth()
		if !ok || subtle.ConstantTimeCompare([]byte(pass), []byte(password)) != 1 {
			w.Header().Set("WWW-Authenticate", `Basic realm="Imob admin", charset="UTF-8"`)
			http.Error(w, "senha necessária", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}
