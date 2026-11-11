package httpx

import (
	"log/slog"
	"net/http"
	"strings"
	"time"
)

// Middleware aplica, de fora para dentro: recuperação de pânico, log de requisição e
// cabeçalhos básicos de segurança.
func Middleware(logger *slog.Logger, next http.Handler) http.Handler {
	return recoverPanics(logger, logRequests(logger, secureHeaders(next)))
}

type statusRecorder struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func (r *statusRecorder) Write(b []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	n, err := r.ResponseWriter.Write(b)
	r.bytes += n
	return n, err
}

// Unwrap deixa o http.ResponseController alcançar o ResponseWriter original.
func (r *statusRecorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }

func logRequests(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w}
		next.ServeHTTP(rec, r)
		if rec.status == 0 {
			rec.status = http.StatusOK
		}
		level := slog.LevelInfo
		switch {
		case rec.status >= 500:
			level = slog.LevelError
		case isProbe(r.URL.Path):
			level = slog.LevelDebug // as sondas do orquestrador não poluem o log
		}
		// Sem IP do cliente: o produto não registra IP (docs/03-arquitetura.md, 5.5).
		logger.Log(r.Context(), level, "requisição",
			"metodo", r.Method,
			"caminho", r.URL.Path,
			"status", rec.status,
			"bytes", rec.bytes,
			"duracao_ms", time.Since(start).Milliseconds(),
		)
	})
}

func recoverPanics(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				if v == http.ErrAbortHandler {
					panic(v)
				}
				logger.Error("pânico ao atender requisição", "caminho", r.URL.Path, "erro", v)
				http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func secureHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("X-Frame-Options", "DENY")
		next.ServeHTTP(w, r)
	})
}

func isProbe(path string) bool {
	return path == "/healthz" || path == "/readyz" || strings.HasPrefix(path, "/healthz/")
}
