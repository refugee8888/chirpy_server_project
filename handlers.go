package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
)

func readinessEndpoint(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(200)
	if _, err := w.Write([]byte("OK")); err != nil {
		log.Fatal(err)
	}
}

func (msg *chirpMessage) validateChirp(w http.ResponseWriter, r *http.Request) {
	type Chirp struct {
		Message string `json:"body"`
	}
	type validateThisChirp struct {
		Error       string `json:"error"`
		CleanedBody string `json:"cleaned_body"`
	}
	statusCode := 200
	decoder := json.NewDecoder(r.Body)
	params := Chirp{}
	err := decoder.Decode(&params)
	if err != nil {
		log.Printf("Error decoding parameters: %s", err)
		w.WriteHeader(500)
		return
	}
	validate := validateThisChirp{}
	if len(params.Message) > 140 {
		statusCode = 400
		validate.Error = fmt.Sprintf("Chirp is too long")

	} else if len(params.Message) == 0 {
		statusCode = 400
		validate.Error = fmt.Sprintf("Chirp can't be empty")
	} else {
		validate.CleanedBody = profaneCheck(params.Message)
	}

	data, err := json.Marshal(validate)
	if err != nil {
		log.Printf("Error marshalling JSON: %s", err)
		w.WriteHeader(500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	w.Write(data)
}

func profaneCheck(msg string) string {
	replace := "****"
	wordList := strings.Split(msg, " ")
	newList := make([]string, 0)
	for i, v := range wordList {
		if strings.ToLower(v) == "kerfuffle" || strings.ToLower(v) == "sharbert" || strings.ToLower(v) == "fornax" {
			newList = append(newList, replace)
		} else {
			newList = append(newList, wordList[i])
		}
	}
	result := strings.Join(newList, " ")

	return result
}

func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg.fileserverHits.Add(1)
		next.ServeHTTP(w, r)
	})
}

func (cfg *apiConfig) reqCount(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(200)
	if _, err := w.Write([]byte(fmt.Sprintf(`<html> 
	<body>
    <h1>Welcome, Chirpy Admin</h1>
    <p>Chirpy has been visited %d times!</p>
  </body>
</html>`, cfg.fileserverHits.Load()))); err != nil {
		log.Fatal(err)
	}
}

func (cfg *apiConfig) reqReset(w http.ResponseWriter, r *http.Request) {
	cfg.fileserverHits.Store(0)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(200)
}
