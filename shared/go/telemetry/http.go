package telemetry

import (
	"errors"
	"net/http"
	"strconv"
	"time"
)

// Observe gives each incoming request an identifier, returned to the caller,
// then logs and measures its outcome. An identifier sent by the caller is ignored: anyone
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

			record(r.Context(), start, r.Method+" "+route(r), strconv.Itoa(rec.status), rec.status >= 500,
				"path", r.URL.Path)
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

// Transport does the same as UnaryClient for outgoing HTTP calls.
type Transport struct{}

func (Transport) RoundTrip(r *http.Request) (*http.Response, error) {
	if id := RequestID(r.Context()); id != "" {
		r = r.Clone(r.Context())
		r.Header.Set(requestIDHeader, id)
	}
	resp, err := http.DefaultTransport.RoundTrip(r)
	if err != nil {
		callFailed(r.Context(), r.URL.Host, r.Method+" "+r.URL.Path, "Unreachable", err)
	} else if resp.StatusCode >= 500 {
		callFailed(r.Context(), r.URL.Host, r.Method+" "+r.URL.Path, strconv.Itoa(resp.StatusCode), errors.New(resp.Status))
	}
	return resp, err
}
