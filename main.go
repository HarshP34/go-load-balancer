package main

import (
	"fmt"
	"log"
	"net/http"

	"load-balancer/balancer"
)

func main() {
	backends := []*balancer.Backend{
		balancer.NewBackend("http://localhost:8081", 1),
		balancer.NewBackend("http://localhost:8082", 3),
		balancer.NewBackend("http://localhost:8083", 2),
	}

	// swap algorithm: &balancer.RoundRobin{} / &balancer.LeastConn{} / &balancer.IPHash{}
	// algo := &balancer.RoundRobin{}
	algo := balancer.NewWeightedRoundRobin(backends)
	lb := balancer.New(backends, algo)

	fmt.Println("HTTP load balancer running on :8080")
	log.Fatal(http.ListenAndServe(":8080", lb))
}
