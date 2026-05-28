package balancer

import (
	"io"
	"log"
	"net"
	"net/http"
	"sync"
)

type LoadBalancer struct {
	backends  []*Backend
	algorithm Algorithm
	clientMap map[string]*Backend
	mu        sync.RWMutex
}

func New(backends []*Backend, algo Algorithm) *LoadBalancer {
	return &LoadBalancer{
		backends:  backends,
		algorithm: algo,
		clientMap: make(map[string]*Backend),
	}
}

func (lb *LoadBalancer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	clientIP, _, _ := net.SplitHostPort(r.RemoteAddr)

	backend := lb.algorithm.Next(clientIP, lb.backends)

	lb.mu.Lock()
	lb.clientMap[clientIP] = backend
	lb.mu.Unlock()

	backend.IncrConn()
	defer backend.DecrConn()

	log.Printf("client=%s method=%s path=%s → backend=%s", clientIP, r.Method, r.RequestURI, backend.URL.Host)

	respCh := make(chan *http.Response, 1)
	errCh  := make(chan error, 1)
	done   := make(chan struct{})

	go lb.forward(r, backend, respCh, errCh)
	go lb.reverse(w, respCh, errCh, done)

	<-done
}

// forward clones the client request and sends it to the backend as-is
func (lb *LoadBalancer) forward(r *http.Request, b *Backend, respCh chan<- *http.Response, errCh chan<- error) {
	outReq, err := http.NewRequest(r.Method, b.URL.String()+r.RequestURI, r.Body)
	if err != nil {
		errCh <- err
		return
	}
	outReq.Header = r.Header.Clone()
	outReq.Host = b.URL.Host

	resp, err := http.DefaultClient.Do(outReq)
	if err != nil {
		errCh <- err
		return
	}
	respCh <- resp
}

// reverse copies the backend response back to the client as-is
func (lb *LoadBalancer) reverse(w http.ResponseWriter, respCh <-chan *http.Response, errCh <-chan error, done chan<- struct{}) {
	defer close(done)

	select {
	case resp := <-respCh:
		defer resp.Body.Close()
		for key, values := range resp.Header {
			for _, v := range values {
				w.Header().Add(key, v)
			}
		}
		w.WriteHeader(resp.StatusCode)
		io.Copy(w, resp.Body)

	case err := <-errCh:
		http.Error(w, "bad gateway: "+err.Error(), http.StatusBadGateway)
	}
}
