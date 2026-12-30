// Package telemetry gives the Go services the same logs and the same request
// identifier. The Python and PHP services write the same fields.
package telemetry

import (
	"context"
	"io"
	"log/slog"
	"os"
)

// SetupLogs turns every log line of the process into one JSON object with the
// name of the service.
func SetupLogs(service string) {
	slog.SetDefault(newLogger(os.Stdout, service))
}

func newLogger(w io.Writer, service string) *slog.Logger {
	return slog.New(requestHandler{slog.NewJSONHandler(w, nil)}).With("service", service)
}

// Fatal logs the error that prevents the service from running, then stops it.
func Fatal(msg string, err error) {
	slog.Error(msg, "error", err)
	os.Exit(1)
}

// requestHandler adds the request identifier found in the context.
type requestHandler struct{ slog.Handler }

func (h requestHandler) Handle(ctx context.Context, r slog.Record) error {
	if id := RequestID(ctx); id != "" {
		r.AddAttrs(slog.String("request_id", id))
	}
	return h.Handler.Handle(ctx, r)
}

func (h requestHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return requestHandler{h.Handler.WithAttrs(attrs)}
}

func (h requestHandler) WithGroup(name string) slog.Handler {
	return requestHandler{h.Handler.WithGroup(name)}
}
