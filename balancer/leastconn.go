package balancer

type LeastConn struct{}

func (lc *LeastConn) Next(_ string, backends []*Backend) *Backend {
    least := backends[0]
    for _, b := range backends[1:] {
        if b.GetConns() < least.GetConns() {
            least = b
        }
    }
    return least
}
