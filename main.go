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
	JWTSecret string
	PolkaKey  string
}

type User struct {
	ID           uuid.UUID `json:"id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	Email        string    `json:"email"`
	Token        string    `json:"token"`
	RefreshToken string    `json:"refresh_token"`
	IsChirpyRed  bool      `json:"is_chirpy_red"`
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
	polkaKey := os.Getenv("POLKA_KEY")
	cfg := &apiConfig{dbQueries: dbQueries, Platform: platform, JWTSecret: os.Getenv("JWT_SECRET"), PolkaKey: polkaKey}
	mux := http.NewServeMux()
	mux.Handle("/app/", http.StripPrefix("/app", cfg.middlewareMetricsInc(http.FileServer(http.Dir("./")))))
	mux.HandleFunc("GET /api/healthz", readinessEndpoint)
	mux.HandleFunc("GET /admin/metrics", cfg.reqCount)

	mux.HandleFunc("POST /admin/reset", cfg.reqReset)

	mux.HandleFunc("POST /api/chirps", cfg.postChirp)
	mux.HandleFunc("POST /api/users", cfg.handlerCreateUser)
	mux.HandleFunc("GET /api/chirps", cfg.getChirps)
	mux.HandleFunc("GET /api/chirps/{chirpID}", cfg.getChirp)
	mux.HandleFunc("POST /api/login", cfg.handlerLoginUser)
	mux.HandleFunc("POST /api/refresh", cfg.postRefresh)

	mux.HandleFunc("POST /api/revoke", cfg.postRevoke)
	mux.HandleFunc("PUT /api/users", cfg.putUserEmailAndPass)
	mux.HandleFunc("DELETE /api/chirps/{chirpID}", cfg.deleteChirp)
	mux.HandleFunc("POST /api/polka/webhooks", cfg.postUpgradeToRed)

	s := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,

		MaxHeaderBytes: 1 << 20,
	}
	log.Fatal(s.ListenAndServe())
}
