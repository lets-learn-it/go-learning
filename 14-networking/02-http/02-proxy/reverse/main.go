package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
	"sync/atomic"
)

type ReverseProxy struct {
	backends []*url.URL
	current  uint64
}

func NewReverseProxy(backendURLs []string) *ReverseProxy {
	urls := make([]*url.URL, len(backendURLs))
	for i, u := range backendURLs {
		parsedURL, err := url.Parse(u)
		if err != nil {
			log.Fatalf("Invalid URL: %v", err)
		}
		urls[i] = parsedURL
	}
	return &ReverseProxy{backends: urls}
}

func (p *ReverseProxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	index := atomic.AddUint64(&p.current, 1) % uint64(len(p.backends))
	target := p.backends[index]
	log.Printf("request from %s -> forwarding to %s", r.RemoteAddr, target.Host)
	proxy := httputil.NewSingleHostReverseProxy(target)
	proxy.ServeHTTP(w, r)
}

func main() {
	// Read backends from BACKENDS env var (comma-separated) or use defaults
	backendsEnv := os.Getenv("BACKENDS")
	var backends []string
	if backendsEnv != "" {
		backends = strings.Split(backendsEnv, ",")
	} else {
		backends = []string{"http://localhost:8081", "http://localhost:8082"}
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("reverse proxy listening on :%s, backends: %v\n", port, backends)
	proxy := NewReverseProxy(backends)
	log.Fatal(http.ListenAndServe(":"+port, proxy))
}
