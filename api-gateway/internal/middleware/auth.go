// ─── JWT Authentication Middleware ─────────────────────────────
package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/MikeCHOKKI/nexusflow/api-gateway/internal/client"
	pb "github.com/MikeCHOKKI/nexusflow/protos/gen/go/nexusflow"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type contextKey string

const UserIDKey contextKey = "user_id"
const UserRoleKey contextKey = "user_role"
const UserEmailKey contextKey = "user_email"
const UserNameKey contextKey = "user_name"

// Auth returns an HTTP middleware that validates JWT tokens via UserService.
// It extracts the Bearer token from the Authorization header and calls
// UserService.ValidateToken() over gRPC. On success the user_id and role
// are injected into the request context.
func Auth(clients *client.Clients) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token, ok := extractBearer(r)
			if !ok {
				writeAuthError(w, http.StatusUnauthorized, "missing or malformed authorization header")
				return
			}

			// Forward token to UserService for validation via gRPC.
			ctx := metadata.AppendToOutgoingContext(r.Context(),
				"authorization", "Bearer "+token,
			)
			user, err := clients.User.ValidateToken(ctx, &pb.ValidateTokenRequest{Token: token})
			switch status.Code(err) {
			case codes.OK:
			case codes.Unavailable, codes.DeadlineExceeded:
				// Not the caller's fault: a 401 would log them out for nothing.
				writeAuthError(w, http.StatusServiceUnavailable, "authentication service unavailable")
				return
			default:
				writeAuthError(w, http.StatusUnauthorized, "invalid or expired token")
				return
			}

			// Inject user context.
			ctx = context.WithValue(r.Context(), UserIDKey, user.GetId())
			ctx = context.WithValue(ctx, UserRoleKey, user.GetRole())
			ctx = context.WithValue(ctx, UserEmailKey, user.GetEmail())
			ctx = context.WithValue(ctx, UserNameKey, user.GetName())
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireAdmin rejects authenticated users who are not administrators.
// It must run after Auth, which puts the role in the request context.
func RequireAdmin(next http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !IsAdmin(r.Context()) {
			writeAuthError(w, http.StatusForbidden, "administrator role required")
			return
		}
		next(w, r)
	})
}

// IsAdmin tells whether the authenticated user is an administrator.
func IsAdmin(ctx context.Context) bool {
	return UserRoleFromContext(ctx) == "admin"
}

// UserIDFromContext extracts the authenticated user's ID from the request context.
func UserIDFromContext(ctx context.Context) string {
	if id, ok := ctx.Value(UserIDKey).(string); ok {
		return id
	}
	return ""
}

// UserRoleFromContext extracts the authenticated user's role from the request context.
func UserRoleFromContext(ctx context.Context) string {
	if role, ok := ctx.Value(UserRoleKey).(string); ok {
		return role
	}
	return ""
}

// UserEmailFromContext extracts the authenticated user's email from the request context.
func UserEmailFromContext(ctx context.Context) string {
	if email, ok := ctx.Value(UserEmailKey).(string); ok {
		return email
	}
	return ""
}

// UserNameFromContext extracts the authenticated user's name from the request context.
func UserNameFromContext(ctx context.Context) string {
	if name, ok := ctx.Value(UserNameKey).(string); ok {
		return name
	}
	return ""
}

func extractBearer(r *http.Request) (string, bool) {
	auth := r.Header.Get("Authorization")
	if len(auth) < 8 || !strings.EqualFold(auth[:7], "Bearer ") {
		return "", false
	}
	return auth[7:], true
}

func writeAuthError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write([]byte(`{"success":false,"data":null,"error":"` + msg + `"}`))
}
