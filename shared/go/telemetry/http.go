package telemetry

import (
	"log/slog"
	"net/http"
	"time"
)

// Observe gives each incoming request an identifier, returned to the caller,
// and logs its outcome. An identifier sent by the caller is ignored: anyone
// could reuse the one of somebody else and blur the logs.
//
// route returns the pattern of the request ("/orders/{id}"), not its path.
func Observe(route func(*http.Request) string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id := newRequestID()
			w.Header().Set(requestIDHeader, id)
			r = r.WithContext(WithRequestID(r.Context(), id))

			rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
			start := time.Now()
			next.ServeHTTP(rec, r)

			level := slog.LevelInfo
			if rec.status >= 500 {
				level = slog.LevelError
			}
			slog.Log(r.Context(), level, "request",
				"operation", r.Method+" "+route(r),
				"path", r.URL.Path,
				"code", rec.status,
				"duration_ms", time.Since(start).Milliseconds())
		})
	}
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

// Transport sends the request identifier along with outgoing HTTP calls.
type Transport struct{}

func (Transport) RoundTrip(r *http.Request) (*http.Response, error) {
	if id := RequestID(r.Context()); id != "" {
		r = r.Clone(r.Context())
		r.Header.Set(requestIDHeader, id)
	}
	return http.DefaultTransport.RoundTrip(r)
}
