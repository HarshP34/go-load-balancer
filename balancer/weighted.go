package balancer

import "sync/atomic"

type WeightedRoundRobin struct {
    current uint64
    expanded []*Backend
}

func NewWeightedRoundRobin(backends []*Backend) *WeightedRoundRobin {
    var expanded []*Backend
    for _, b := range backends {
        for i := 0; i < b.Weight; i++ {
            expanded = append(expanded, b)
        }
    }
    return &WeightedRoundRobin{expanded: expanded}
}

func (wrr *WeightedRoundRobin) Next(_ string, _ []*Backend) *Backend {
    idx := atomic.AddUint64(&wrr.current, 1) - 1
    return wrr.expanded[idx%uint64(len(wrr.expanded))]
}
