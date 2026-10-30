package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"

	"github.com/qinyul/cash-flow-engine/b2b-dashboard-backend/pkg/logger"
)

func generateTraceID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func TraceMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Vercel standardizes on x-vercel-id, fallback to x-request-id
		traceID := r.Header.Get("x-vercel-id")
		if traceID == "" {
			traceID = r.Header.Get("x-request-id")
		}
		if traceID == "" {
			traceID = generateTraceID()
		}

		// Inject into context
		ctx := context.WithValue(r.Context(), logger.TraceIDKey, traceID)

		// Echo back to the client
		w.Header().Set("x-request-id", traceID)

		next.ServeHTTP(w, r.WithContext(ctx))
	}
}
