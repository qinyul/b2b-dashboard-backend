package middleware

import "net/http"

type Middleware func(http.HandlerFunc) http.HandlerFunc

// Chain executes middlewares from left to right (e.g., Trace -> Logger -> Auth -> Handler)
func Chain(handler http.HandlerFunc, middlewares ...Middleware) http.HandlerFunc {
	for i := len(middlewares) - 1; i >= 0; i-- {
		handler = middlewares[i](handler)
	}
	return handler
}
