package main

import (
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"
)

const serviceName = "service-b"

// hello handles GET /hello — this service's own endpoint.
func hello(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello from " + serviceName))
}

// pollPeer runs forever: every interval, GET the peer's /hello
// endpoint and log whatever comes back (or the error).
func pollPeer(peerURL string, interval time.Duration) {
	client := &http.Client{Timeout: 5 * time.Second}
	for {
		resp, err := client.Get(peerURL)
		if err != nil {
			log.Printf("poll: request to %s failed: %v", peerURL, err)
			time.Sleep(interval)
			continue
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			log.Printf("poll: reading body from %s failed: %v", peerURL, err)
		} else {
			log.Printf("poll ok: %s -> %q", peerURL, string(body))
		}
		time.Sleep(interval)
	}
}

// getEnv returns the env var value or a default if unset.
func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	// Config via env vars so each service is independently startable
	// and independently configurable (no shared code/config required).
	port := getEnv("PORT", "8082")
	peerURL := getEnv("PEER_URL", "http://localhost:8081/hello")
	pollSecs, err := strconv.Atoi(getEnv("POLL_INTERVAL_SECS", "5"))
	if err != nil {
		log.Fatalf("POLL_INTERVAL_SECS must be a number: %v", err)
	}

	log.Printf("%s starting: port=%s peer=%s pollSecs=%d", serviceName, port, peerURL, pollSecs)

	// Poller runs in its own goroutine so it doesn't block the HTTP server.
	go pollPeer(peerURL, time.Duration(pollSecs)*time.Second)

	mux := http.NewServeMux()
	mux.HandleFunc("/hello", hello)

	log.Printf("%s listening on :%s", serviceName, port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatal(err)
	}
}
