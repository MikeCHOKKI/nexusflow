package middleware

import (
	"context"
	"testing"
	"time"
)

// Every request goes through Redis first: when it is down, several connection
// attempts per request add up to seconds.
func TestRedisDownIsNoticedAtTheFirstAttempt(t *testing.T) {
	rdb, err := NewRedisClient("redis://127.0.0.1:1")
	if err != nil {
		t.Fatal(err)
	}
	defer rdb.Close()

	start := time.Now()
	if err := rdb.Ping(context.Background()).Err(); err == nil {
		t.Fatal("no Redis listens on this port")
	}
	if waited := time.Since(start); waited > 300*time.Millisecond {
		t.Errorf("waited %v for a refused connection: the client tried again", waited)
	}
}
