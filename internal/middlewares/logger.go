package middlewares

import (
	"log/slog"
	"net/http"
	"time"
)

type responseRecorder struct {
	http.ResponseWriter
	statusCode int
	written    bool
}

func newResponseRecorder(writter http.ResponseWriter) *responseRecorder {
	return &responseRecorder{
		ResponseWriter: writter,
		statusCode:     http.StatusOK,
	}
}

func (rr *responseRecorder) WriteHeader(code int) {
	if !rr.written {
		rr.statusCode = code
		rr.written = true
		rr.ResponseWriter.WriteHeader(code)
	}
}

func (rr *responseRecorder) Write(b []byte) (int, error) {
	if !rr.written {
		rr.WriteHeader(http.StatusOK)
	}

	return rr.ResponseWriter.Write(b)
}

func Logger(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				start := time.Now()
				rec := newResponseRecorder(w)

				//llamar al siguiente hanlder
				next.ServeHTTP(rec, r)

				//log estructurado
				logger.InfoContext(
					r.Context(),
					"request completado",
					slog.String("method", r.Method),
					slog.String("paht", r.URL.Path),
					slog.Int("status", rec.statusCode),
					slog.Duration("duraton", time.Since(start)),
					slog.String("remote_addr", r.RemoteAddr),
				)

			},
		)
	}
}
