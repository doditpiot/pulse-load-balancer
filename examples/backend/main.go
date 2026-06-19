package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
)

// A throwaway upstream so you can watch the load balancer spread traffic.
// Start a few on different ports with different names, then point pulse at them.
func main() {
	addr := flag.String("addr", ":9001", "listen address")
	name := flag.String("name", "", "instance name shown in responses")
	flag.Parse()

	id := *name
	if id == "" {
		if h, err := os.Hostname(); err == nil && h != "" {
			id = h
		} else {
			id = *addr
		}
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, "ok")
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "served by %s\n", id)
	})

	log.Printf("backend %q listening on %s", id, *addr)
	if err := http.ListenAndServe(*addr, mux); err != nil {
		log.Fatal(err)
	}
}
