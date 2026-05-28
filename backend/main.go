package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	port := "8081"
	if len(os.Args) > 1 {
		port = os.Args[1]
	}

	http.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "pong from backend :%s\n", port)
	})

	log.Printf("backend server running on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
