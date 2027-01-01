// ─── Rate Limiting Middleware (compteur par minute dans Redis) ──
package middleware

import (
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/MikeCHOKKI/nexusflow/shared/go/telemetry"
	"github.com/redis/go-redis/v9"
)

const (
	maxRequestsPerMinute = 100
	rateLimitWindow      = time.Minute
)

// RateLimit returns an HTTP middleware that counts the requests of each
// client IP in Redis, minute by minute. Returns HTTP 429 when the limit is exceeded.
func RateLimit(rdb *redis.Client, ips *ClientIP) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := ips.Of(r)
			key := fmt.Sprintf("ratelimit:%s", ip)

			// Counting and expiry go together: a counter left without expiry
			// would lock the client out for good.
			pipe := rdb.TxPipeline()
			hits := pipe.Incr(r.Context(), key)
			pipe.ExpireNX(r.Context(), key, rateLimitWindow)
			if _, err := pipe.Exec(r.Context()); err != nil {
				slog.WarnContext(r.Context(), "Redis unavailable, rate limit not applied", "error", err)
				next.ServeHTTP(w, r)
				return
			}

			if hits.Val() > maxRequestsPerMinute {
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("Retry-After", "60")
				w.WriteHeader(http.StatusTooManyRequests)
				writeRateLimitError(w, "rate limit exceeded: 100 req/min")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// redisTimeout is short: every request goes through Redis first, and must go on
// without it when it is down.
const redisTimeout = 300 * time.Millisecond

// NewRedisClient creates a Redis client. It does not connect yet: the gateway
// can start, and keep working, while Redis is down.
func NewRedisClient(redisURL string) (*redis.Client, error) {
	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, fmt.Errorf("redis parse url: %w", err)
	}
	opts.DialTimeout = redisTimeout
	opts.ReadTimeout = redisTimeout
	opts.WriteTimeout = redisTimeout
	opts.PoolTimeout = redisTimeout
	opts.MaxRetries = -1   // no retry
	opts.DialerRetries = 1 // one connection attempt, 5 by default
	redis.SetLogger(telemetry.LibraryLogger{})
	return redis.NewClient(opts), nil
}

func writeRateLimitError(w http.ResponseWriter, msg string) {
	w.Write([]byte(`{"success":false,"data":null,"error":"` + msg + `"}`))
}
