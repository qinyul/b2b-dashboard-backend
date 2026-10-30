package logger

import (
	"context"
	"log/slog"
	"os"
)

type contextKey string

// TraceIDKey is the unexported context key used to store the trace ID safely
const TraceIDKey = contextKey("trace_id")

// Init sets the global slog logger to use JSON formatting
func Init() {
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})
	slog.SetDefault(slog.New(handler))
}

// FromContext extracts the trace_id and returns a logger enriched with it
func FromContext(ctx context.Context) *slog.Logger {
	logger := slog.Default()
	if traceID, ok := ctx.Value(TraceIDKey).(string); ok {
		return logger.With(slog.String("trace_id", traceID))
	}
	return logger
}
