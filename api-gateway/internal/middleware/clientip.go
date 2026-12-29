package middleware

import (
	"context"
	"net"
	"net/http"
	"sync"
	"time"
)

const proxyLookupTTL = 30 * time.Second

// ClientIP finds the address of the caller. The X-Real-IP header is only
// trusted when the request comes from our own reverse proxy: anyone else could
// send a different value each time and escape the rate limit.
type ClientIP struct {
	proxyHost string
	lookup    func(ctx context.Context, host string) ([]string, error)

	mu      sync.Mutex
	proxies map[string]bool
	expires time.Time
}

// NewClientIP trusts the given proxy host name. An empty name trusts no one.
func NewClientIP(proxyHost string) *ClientIP {
	return &ClientIP{proxyHost: proxyHost, lookup: net.DefaultResolver.LookupHost}
}

// Of returns the client address, without its port.
func (c *ClientIP) Of(r *http.Request) string {
	peer, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		peer = r.RemoteAddr
	}
	if real := r.Header.Get("X-Real-IP"); net.ParseIP(real) != nil && c.isProxy(r.Context(), peer) {
		return real
	}
	return peer
}

// isProxy resolves the proxy name and keeps the answer for a while: the proxy
// starts after the gateway and its address changes when it is recreated.
func (c *ClientIP) isProxy(ctx context.Context, peer string) bool {
	if c.proxyHost == "" {
		return false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if time.Now().After(c.expires) {
		ctx, cancel := context.WithTimeout(ctx, time.Second)
		defer cancel()
		addrs, _ := c.lookup(ctx, c.proxyHost)
		c.proxies = make(map[string]bool, len(addrs))
		for _, addr := range addrs {
			c.proxies[addr] = true
		}
		c.expires = time.Now().Add(proxyLookupTTL)
	}
	return c.proxies[peer]
}
