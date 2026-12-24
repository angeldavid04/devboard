// Package middlewares offers http wrappers to run functionalities before or after an endpoint
package middlewares

import (
	"log/slog"
	"net/http"
	"time"
)

type responseRecorder struct {
	http.ResponseWriter // embedded
	statusCode          int
	written             bool
}

func newResponseRecorder(writer http.ResponseWriter) *responseRecorder {
	return &responseRecorder{
		ResponseWriter: writer,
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

// Logger returns a middleware that logs each request with log package
func Logger(logger *slog.Logger) func(http.Handler) http.Handler {
	// Función que conecta los handlers
	return func(next http.Handler) http.Handler {
		// Función que hace el trabajo en cada petición
		return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			start := time.Now()
			rec := newResponseRecorder(writer)

			// llamar al siguiente handler
			next.ServeHTTP(rec, request)

			// log estructurado
			logger.InfoContext(request.Context(), "request completado",
				slog.String("method", request.Method),
				slog.String("path", request.URL.Path),
				slog.Int("status", rec.statusCode),
				slog.Duration("duration", time.Since(start)),
				slog.String("remote_addr", request.RemoteAddr),
			)
		})
	}
}
