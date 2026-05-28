package balancer

import "sync/atomic"

type RoundRobin struct {
    current uint64
}

func (rr *RoundRobin) Next(_ string, backends []*Backend) *Backend {
    idx := atomic.AddUint64(&rr.current, 1) - 1
    return backends[idx%uint64(len(backends))]
}
