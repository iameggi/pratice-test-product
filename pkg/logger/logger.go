package logger

import (
	"context"
	"log/slog"
	"os"
)

type contextKey string

const TraceIDKey = contextKey("traceId")

func InitLogger() {
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})

	slog.SetDefault(slog.New(handler))
}

func Info(ctx context.Context, msg string, args ...any) {
	traceID, ok := ctx.Value(TraceIDKey).(string)
	if !ok || traceID == "" {
		traceID = "no-trace-id"
	}

	args = append(args, slog.String("trace_id", traceID))
	slog.Info(msg, args...)
}

func Error(ctx context.Context, msg string, err error, args ...any) {
	traceID, ok := ctx.Value(TraceIDKey).(string)
	if !ok || traceID == "" {
		traceID = "no-trace-id"
	}

	args = append(args, slog.String("trace_id", traceID))
	if err != nil {
		args = append(args, slog.String("error_detail", err.Error()))
	}

	slog.Error(msg, args...)
}
