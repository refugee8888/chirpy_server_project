package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/refugee8888/freddy/internal/auth"
	"github.com/refugee8888/freddy/internal/database"
)

func readinessEndpoint(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(200)
	if _, err := w.Write([]byte("OK")); err != nil {
		log.Fatal(err)
	}
}

func (cfg *apiConfig) postChirp(w http.ResponseWriter, r *http.Request) {
	type sendChirp struct {
		Message string    `json:"body"`
		UserId  uuid.UUID `json:"user_id"`
	}

	statusCode := 201
	decoder := json.NewDecoder(r.Body)
	params := sendChirp{}
	err := decoder.Decode(&params)
	if err != nil {
		log.Printf("Error decoding parameters: %s", err)
		w.WriteHeader(500)
		return
	}
	if len(params.Message) > 140 {
		statusCode = 400
		w.WriteHeader(statusCode)
		log.Println("Chirp is too long")
		return

	} else if len(params.Message) == 0 {
		statusCode = 400
		w.WriteHeader(statusCode)
		log.Printf("Chirp is too long")
		return
	}
	cleaned := profaneCheck(params.Message)

	chirp, err := cfg.dbQueries.CreateChirp(r.Context(), database.CreateChirpParams{cleaned, params.UserId})
	if err != nil {
		w.WriteHeader(500)

		return
	}
	type structChirp struct {
		ID        uuid.UUID `json:"id"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
		Body      string    `json:"body"`
		UserID    uuid.UUID `json:"user_id"`
	}

	chirpData, err := json.Marshal(structChirp{
		ID:        chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
		Body:      chirp.Body,
		UserID:    chirp.UserID,
	})
	if err != nil {
		log.Printf("Error marshalling JSON: %s", err)
		w.WriteHeader(500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	w.Write(chirpData)
}

func (cfg *apiConfig) getChirps(w http.ResponseWriter, r *http.Request) {
	statusCode := 200
	type structChirp struct {
		ID        uuid.UUID `json:"id"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
		Body      string    `json:"body"`
		UserID    uuid.UUID `json:"user_id"`
	}
	chirpsHolder := make([]structChirp, 0)
	allChirps, err := cfg.dbQueries.GetChirps(r.Context())
	if err != nil {
		log.Printf("Failed to retrieve chirs: %s", err)
		w.WriteHeader(400)
		return
	}

	for _, v := range allChirps {
		chirpsHolder = append(chirpsHolder, structChirp{
			ID: v.ID, CreatedAt: v.CreatedAt,
			UpdatedAt: v.UpdatedAt, Body: v.Body, UserID: v.UserID,
		})
	}

	data, err := json.Marshal(chirpsHolder)
	if err != nil {
		log.Printf("Error marshalling JSON: %s", err)
		w.WriteHeader(400)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	w.Write(data)
}

func (cfg *apiConfig) getChirp(w http.ResponseWriter, r *http.Request) {
	statusCode := 200
	idString := r.PathValue("chirpID")
	getUUID, err := uuid.Parse(idString)
	if err != nil {
		log.Printf("Invalid value: %s", err)
		w.WriteHeader(404)
		return
	}
	type structChirp struct {
		ID        uuid.UUID `json:"id"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
		Body      string    `json:"body"`
		UserID    uuid.UUID `json:"user_id"`
	}
	chirpGet, err := cfg.dbQueries.GetChirp(r.Context(), getUUID)
	if err != nil {
		log.Printf("Chirp not found: %s", err)
		w.WriteHeader(404)
		return
	}
	data, err := json.Marshal(structChirp{
		ID:        chirpGet.ID,
		CreatedAt: chirpGet.CreatedAt,
		UpdatedAt: chirpGet.UpdatedAt,
		Body:      chirpGet.Body,
		UserID:    chirpGet.UserID,
	})
	if err != nil {
		log.Printf("Error encoding chirp json: %s", err)
		w.WriteHeader(400)
		return
	}
	w.WriteHeader(statusCode)
	w.Header().Set("Content-Type", "application/json")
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

func (cfg *apiConfig) handlerCreateUser(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Password string `json:"password"`
		Email    string `json:"email"`
	}
	decoder := json.NewDecoder(r.Body)
	param := parameters{}

	err := decoder.Decode(&param)
	if err != nil {
		log.Printf("Error decoding parameters: %s", err)
		w.WriteHeader(500)
		return

	}
	hashed, err := auth.HashPassword(param.Password)
	if err != nil {
		log.Printf("Password encryption error: %s", err)
		w.WriteHeader(400)
		return
	}
	statusCode := 201
	user, err := cfg.dbQueries.CreateUser(r.Context(), database.CreateUserParams{param.Email, hashed})
	if err != nil {
		log.Printf("Cannot create user: %s", err)
		w.WriteHeader(400)
		return
	} else {
		log.Println("User created")
	}
	data, err := json.Marshal(User{
		ID:        user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Email:     user.Email,
	})
	if err != nil {
		log.Printf("Error marshalling JSON: %s", err)
		w.WriteHeader(500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	w.Write(data)
}

func (cfg *apiConfig) handlerLoginUser(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Password string `json:"password"`
		Email    string `json:"email"`
	}
	decoder := json.NewDecoder(r.Body)
	param := parameters{}

	err := decoder.Decode(&param)
	if err != nil {
		log.Printf("Error decoding parameters: %s", err)
		w.WriteHeader(500)
		return

	}
	if err != nil {
		log.Printf("Password encryption error: %s", err)
		w.WriteHeader(400)
		return
	}
	statusCode := 200
	user, err := cfg.dbQueries.LoginUserByEmail(r.Context(), param.Email)
	if err != nil {
		log.Printf("Cannot retrieve user: %s", err)
		w.WriteHeader(400)
		return
	}
	checked, err := auth.CheckPasswordHash(param.Password, user.HashedPassword)
	if err != nil {
		log.Printf("Password checker failed: %s", err)
		w.WriteHeader(401)
		return

	}
	if checked {

		data, err := json.Marshal(User{
			ID:        user.ID,
			CreatedAt: user.CreatedAt,
			UpdatedAt: user.UpdatedAt,
			Email:     user.Email,
		})
		if err != nil {
			log.Printf("Error marshalling JSON: %s", err)
			w.WriteHeader(500)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(statusCode)
		w.Write(data)
	} else {

		log.Println("Unauthorized access")
		w.WriteHeader(401)
		return
	}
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
	if cfg.Platform != "dev" {
		w.WriteHeader(403)
		return
	}
	cfg.fileserverHits.Store(0)
	cfg.dbQueries.DeleteUsers(r.Context())

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(200)
}
