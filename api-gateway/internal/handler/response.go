// ─── Uniform JSON Response Helpers ────────────────────────────
package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"regexp"

	"github.com/gorilla/mux"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// JSONResponse is the standard envelope for all API responses.
type JSONResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data"`
	Error   string      `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(JSONResponse{
		Success: status >= 200 && status < 300,
		Data:    data,
	})
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"message": msg})
}

func writeSuccess(w http.ResponseWriter, status int, data interface{}) {
	writeJSON(w, status, data)
}

// parseInt converts a string to int with a fallback default.
func parseInt(s string, def int) int {
	if s == "" {
		return def
	}
	var n int
	for _, c := range s {
		if c < '0' || c > '9' {
			return def
		}
		n = n*10 + int(c-'0')
	}
	return n
}

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}(-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}$`)

// RequireUUID answers 404 to a malformed {id}, which would otherwise reach the
// database and look like a failure of the service.
func RequireUUID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if id, ok := mux.Vars(r)["id"]; ok && !uuidPattern.MatchString(id) {
			writeError(w, http.StatusNotFound, "not found")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// writeGRPCError translates the failure of an internal service. Its details stay
// in our logs.
func writeGRPCError(w http.ResponseWriter, r *http.Request, err error) {
	s := status.Convert(err)
	switch s.Code() {
	case codes.InvalidArgument:
		writeError(w, http.StatusBadRequest, s.Message())
	case codes.NotFound:
		writeError(w, http.StatusNotFound, s.Message())
	case codes.Unauthenticated:
		writeError(w, http.StatusUnauthorized, s.Message())
	case codes.FailedPrecondition, codes.AlreadyExists:
		writeError(w, http.StatusConflict, s.Message())
	case codes.Unavailable, codes.DeadlineExceeded:
		slog.ErrorContext(r.Context(), "service unavailable", "error", err)
		writeError(w, http.StatusServiceUnavailable, "service unavailable, try again later")
	default:
		slog.ErrorContext(r.Context(), "service failed", "error", err)
		writeError(w, http.StatusInternalServerError, "internal error")
	}
}
