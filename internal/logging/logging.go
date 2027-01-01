package logging

import (
	"context"
	"log/slog"
	"net/http"
	"time"
)

func HTTP(req *http.Request, res *http.Response, err error, duration time.Duration) {
	attrs := []any{
		slog.Duration("duration", duration),
		slog.Int("status", res.StatusCode),
		slog.String("method", req.Method),
		slog.String("url", req.URL.String()),
	}
	if err != nil {
		attrs = append(attrs, slog.String("error", err.Error()))
	}
	FromContext(req.Context()).DebugContext(req.Context(), "Remote HTTP call", attrs...)
}

type contextKey int

const (
	attrsKey  contextKey = iota
	loggerKey contextKey = iota
)

func WithAttrs(ctx context.Context, attr ...slog.Attr) context.Context {
	var existing []slog.Attr
	if v := ctx.Value(attrsKey); v != nil {
		existing = v.([]slog.Attr)
	}
	return context.WithValue(ctx, attrsKey, append(existing, attr...))
}

func ContextWithLogger(ctx context.Context, logger *slog.Logger) context.Context {
	return context.WithValue(ctx, loggerKey, logger)
}

func FromContext(ctx context.Context) *slog.Logger {
	return ctx.Value(loggerKey).(*slog.Logger)
}

var _ slog.Handler = WithAttrsFromContextHandler{}

type WithAttrsFromContextHandler struct {
	Parent slog.Handler
}

func (w WithAttrsFromContextHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return w.Parent.Enabled(ctx, level)
}

func (w WithAttrsFromContextHandler) Handle(ctx context.Context, record slog.Record) error {
	if v := ctx.Value(attrsKey); v != nil {
		record.AddAttrs(v.([]slog.Attr)...)
	}

	return w.Parent.Handle(ctx, record)
}

func (w WithAttrsFromContextHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return WithAttrsFromContextHandler{w.Parent.WithAttrs(attrs)}
}

func (w WithAttrsFromContextHandler) WithGroup(name string) slog.Handler {
	return WithAttrsFromContextHandler{w.Parent.WithGroup(name)}
}
