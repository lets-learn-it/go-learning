package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

type Response struct {
	Name      string      `json:"name"`
	Path      string      `json:"path"`
	Method    string      `json:"method"`
	Timestamp string      `json:"timestamp"`
	RemoteIP  string      `json:"remote_ip"`
	Headers   http.Header `json:"headers"`
}

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintf(os.Stderr, "usage: %s <name> <port>\n", os.Args[0])
		os.Exit(1)
	}

	name := os.Args[1]
	port := os.Args[2]

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		log.Printf("request from %s | host: %s | X-Forwarded-For: %s", r.RemoteAddr, r.Host, r.Header.Get("X-Forwarded-For"))

		resp := Response{
			Name:      name,
			Path:      r.URL.Path,
			Method:    r.Method,
			Timestamp: time.Now().Format(time.RFC3339),
			RemoteIP:  r.RemoteAddr,
			Headers:   r.Header,
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	})

	fmt.Printf("server %q listening on :%s\n", name, port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
