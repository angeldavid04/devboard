package middlewares

import (
	"log/slog"
	"net/http"
	"runtime/debug"
)

// Recovery returns a middleware that recovers from panics and logs them.
func Recovery(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			defer func() {
				// Standard pattern to recover from panics.
				if err := recover(); err != nil {
					stack := debug.Stack() // Stack trace

					logger.ErrorContext(request.Context(), "panic recuperado",
						slog.Any("error", err),
						slog.String("stack", string(stack)),
						slog.String("path", request.URL.Path),
					)

					http.Error(writer, "error interno del servidor", http.StatusInternalServerError)
				}
			}()

			next.ServeHTTP(writer, request)
		})
	}
}
