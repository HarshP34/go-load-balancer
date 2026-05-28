package balancer

import (
	"net/url"
	"sync/atomic"
)

type Backend struct {
	URL         *url.URL
	Weight      int
	ActiveConns int64
}

func NewBackend(rawURL string, weight int) *Backend {
	u, _ := url.Parse(rawURL)
	return &Backend{URL: u, Weight: weight}
}

func (b *Backend) IncrConn()       { atomic.AddInt64(&b.ActiveConns, 1) }
func (b *Backend) DecrConn()       { atomic.AddInt64(&b.ActiveConns, -1) }
func (b *Backend) GetConns() int64 { return atomic.LoadInt64(&b.ActiveConns) }
