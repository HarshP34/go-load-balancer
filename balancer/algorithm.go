package balancer

type Algorithm interface {
    Next(clientIP string, backends []*Backend) *Backend
}
