package balancer

import (
	"hash/fnv"
)

type IPHash struct{}

func (ih *IPHash) Next(clientIP string, backends []*Backend) *Backend {
    h := fnv.New32a()
    h.Write([]byte(clientIP))
    idx := h.Sum32() % uint32(len(backends))
    return backends[idx]
}
