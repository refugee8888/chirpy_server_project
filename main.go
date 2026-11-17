package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"sync/atomic"
	"time"

	"github.com/google/uuid"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/refugee8888/freddy/internal/database"
)

type apiConfig struct {
	fileserverHits atomic.Int32

	dbQueries *database.Queries
	Platform  string
}

type chirpMessage struct {
	Body string
}

type User struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Email     string    `json:"email"`
}

func main() {
	if err := godotenv.Load(); err != nil {
		return
	}
	dbURL := os.Getenv("DB_URL")
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		return
	}
	dbQueries := database.New(db)
	platform := os.Getenv("PLATFORM")
	cfg := &apiConfig{dbQueries: dbQueries, Platform: platform}
	msg := &chirpMessage{}
	mux := http.NewServeMux()
	mux.Handle("/app/", http.StripPrefix("/app", cfg.middlewareMetricsInc(http.FileServer(http.Dir("./")))))
	mux.HandleFunc("GET /api/healthz", readinessEndpoint)
	mux.HandleFunc("GET /admin/metrics", cfg.reqCount)

	mux.HandleFunc("POST /admin/reset", cfg.reqReset)

	mux.HandleFunc("POST /api/validate_chirp", msg.validateChirp)
	mux.HandleFunc("POST /api/users", cfg.handlerCreateUser)

	s := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,

		MaxHeaderBytes: 1 << 20,
	}
	log.Fatal(s.ListenAndServe())
}
