package middlewares

import (
	"net/http"
	"slices"
)

// Middleware defines the standard middleware contract.
type Middleware func(http.Handler) http.Handler

// Chain applies multiple middlewares, with the first one being the outermost.
func Chain(handler http.Handler, middlewares ...Middleware) http.Handler {
	for _, m := range slices.Backward(middlewares) {
		handler = m(handler)
	}

	return handler
}
