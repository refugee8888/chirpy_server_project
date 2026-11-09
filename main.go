package main

import (
	"log"
	"net/http"
	"time"
)

type requestRouter struct{}

type Srver struct {
	Addr    string
	Handler http.Handler
}

func (requestRouter) ServeHTTP(http.ResponseWriter, *http.Request) {}

func main() {
	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.Dir("./")))

	s := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,

		MaxHeaderBytes: 1 << 20,
	}
	log.Fatal(s.ListenAndServe())
}
