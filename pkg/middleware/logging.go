package middleware

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/qinyul/cash-flow-engine/b2b-dashboard-backend/pkg/logger"
)

// responseRecorder captures the status code written by the handler
type responseRecorder struct {
	http.ResponseWriter
	status int
}

func (r *responseRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func RequestLogger(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		log := logger.FromContext(r.Context())

		log.Info("Request started",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
		)

		recorder := &responseRecorder{
			ResponseWriter: w,
			status:         http.StatusOK, // Default if WriteHeader is not explicitly called
		}

		next.ServeHTTP(recorder, r.WithContext(r.Context()))

		duration := time.Since(start).Milliseconds()

		log.Info("Request completed",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.Int("status", recorder.status),
			slog.Int64("duration_ms", duration),
		)
	}
}
