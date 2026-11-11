package main

import (
	"log"
	"net/http"
	"sync/atomic"
	"time"
)

type apiConfig struct {
	fileserverHits atomic.Int32
}

type chirpMessage struct {
	Body string
}

func main() {
	cfg := &apiConfig{}
	msg := &chirpMessage{}
	mux := http.NewServeMux()
	mux.Handle("/app/", http.StripPrefix("/app", cfg.middlewareMetricsInc(http.FileServer(http.Dir("./")))))
	mux.HandleFunc("GET /api/healthz", readinessEndpoint)
	mux.HandleFunc("GET /admin/metrics", cfg.reqCount)

	mux.HandleFunc("POST /admin/reset", cfg.reqReset)

	mux.HandleFunc("POST /api/validate_chirp", msg.validateChirp)

	s := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,

		MaxHeaderBytes: 1 << 20,
	}
	log.Fatal(s.ListenAndServe())
}
