package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sort"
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
		Message string `json:"body"`
	}
	statusCode := 201

	bearerToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		log.Printf("Couldn't fetch token: %s", err)

		w.WriteHeader(401)
		return
	}

	decoder := json.NewDecoder(r.Body)
	params := sendChirp{}

	err = decoder.Decode(&params)
	if err != nil {
		log.Printf("Error decoding parameters: %s", err)
		w.WriteHeader(500)
		return
	}
	id, err := auth.ValidateJWT(bearerToken, cfg.JWTSecret)
	if err != nil {
		log.Printf("Invalid token: %s", err)
		w.WriteHeader(401)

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

	chirp, err := cfg.dbQueries.CreateChirp(r.Context(), database.CreateChirpParams{cleaned, id})
	if err != nil {
		w.WriteHeader(401)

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
	authorIDParam := r.URL.Query().Get("author_id")
	sortParam := r.URL.Query().Get("sort")

	var authorID uuid.UUID
	if authorIDParam != "" {
		var err error
		authorID, err = uuid.Parse(authorIDParam)
		if err != nil {
			fmt.Printf("Error parsing query value: %s", err)
			w.WriteHeader(404)
			return
		}
	}

	type structChirp struct {
		ID        uuid.UUID `json:"id"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
		Body      string    `json:"body"`
		UserID    uuid.UUID `json:"user_id"`
	}

	allChirps, err := cfg.dbQueries.GetChirps(r.Context())
	if err != nil {
		log.Printf("Failed to retrieve chirs: %s", err)
		w.WriteHeader(400)
		return
	}

	chirpsHolder := make([]structChirp, 0)
	for _, v := range allChirps {
		if authorIDParam != "" && v.UserID != authorID {
			continue
		}
		chirpsHolder = append(chirpsHolder, structChirp{
			ID: v.ID, CreatedAt: v.CreatedAt,
			UpdatedAt: v.UpdatedAt, Body: v.Body, UserID: v.UserID,
		})
	}

	if sortParam == "desc" {
		sort.Slice(chirpsHolder, func(i, j int) bool {
			return chirpsHolder[i].CreatedAt.After(chirpsHolder[j].CreatedAt)
		})
	} else {
		sort.Slice(chirpsHolder, func(i, j int) bool {
			return chirpsHolder[i].CreatedAt.Before(chirpsHolder[j].CreatedAt)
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
		ID:          user.ID,
		CreatedAt:   user.CreatedAt,
		UpdatedAt:   user.UpdatedAt,
		Email:       user.Email,
		IsChirpyRed: user.IsChirpyRed,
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
		token, err := auth.MakeJWT(user.ID, cfg.JWTSecret, 1*time.Hour)
		if err != nil {
			log.Printf("Error crating login token: %s", err)
			w.WriteHeader(401)
			return
		}
		rToken := auth.MakeRefreshToken()
		refreshToken, err := cfg.dbQueries.CreateRefreshToken(r.Context(), database.CreateRefreshTokenParams{rToken, user.ID, time.Now().Add(60 * 24 * time.Hour)})
		if err != nil {
			log.Printf("Error creating refresh toke: %s", err)
			w.WriteHeader(401)
			return
		}

		data, err := json.Marshal(User{
			ID:           user.ID,
			CreatedAt:    user.CreatedAt,
			UpdatedAt:    user.UpdatedAt,
			Email:        user.Email,
			Token:        token,
			RefreshToken: refreshToken.Token,
			IsChirpyRed:  user.IsChirpyRed,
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

func (cfg *apiConfig) postRefresh(w http.ResponseWriter, r *http.Request) {
	statusCode := 200
	bearerToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		fmt.Printf("invalid bearer token: %s", err)
		w.WriteHeader(401)
		return
	}
	query, err := cfg.dbQueries.GetUserFromRefreshToken(r.Context(), bearerToken)
	if err != nil {
		fmt.Printf("Could not fetch token: %s", err)
		w.WriteHeader(401)
		return

	}
	type Token struct {
		Token string `json:"token"`
	}
	jwtCreated, err := auth.MakeJWT(query.UserID, cfg.JWTSecret, 60*time.Hour)
	if err != nil {
		fmt.Printf("Error creating token: %s", err)
		w.WriteHeader(401)
		return
	}
	data, err := json.Marshal(Token{Token: jwtCreated})
	if err != nil {
		fmt.Printf("Error encoding json: %s", err)
		w.WriteHeader(401)
		return

	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	w.Write(data)
}

func (cfg *apiConfig) postRevoke(w http.ResponseWriter, r *http.Request) {
	statusCode := 204
	bearerToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		fmt.Printf("invalid bearer token: %s", err)
		w.WriteHeader(401)
		return
	}
	err = cfg.dbQueries.RevokeRefreshToken(r.Context(), bearerToken)
	if err != nil {
		fmt.Printf("Query could not be made: %s", err)
		w.WriteHeader(401)
		return

	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
}

func (cfg *apiConfig) putUserEmailAndPass(w http.ResponseWriter, r *http.Request) {
	statusCode := 200
	bearerToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		fmt.Printf("Couldn't get bearer token: %s", err)
		w.WriteHeader(401)
		return
	}
	valid, err := auth.ValidateJWT(bearerToken, cfg.JWTSecret)
	if err != nil {
		log.Printf("Invalid token: %s", err)
		w.WriteHeader(401)
		return
	}

	type newuserinfo struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	decoder := json.NewDecoder(r.Body)
	param := newuserinfo{}
	err = decoder.Decode(&param)
	if err != nil {
		fmt.Printf("Could not decode json: %s", err)
		w.WriteHeader(401)
		return

	}
	newPass, err := auth.HashPassword(param.Password)
	if err != nil {
		fmt.Printf("Password could not be hased: %s", err)
		w.WriteHeader(401)
		return
	}

	updatedUser, err := cfg.dbQueries.UserPassAndEmailUpdate(r.Context(), database.UserPassAndEmailUpdateParams{valid, param.Email, newPass})
	if err != nil {
		fmt.Printf("Could not update user info: %s", err)
		w.WriteHeader(401)
		return
	}
	data, err := json.Marshal(User{
		ID:        updatedUser.ID,
		CreatedAt: updatedUser.CreatedAt,
		UpdatedAt: time.Now(),
		Email:     updatedUser.Email,
	})
	if err != nil {
		fmt.Printf("Error encoding json: %s", err)
		w.WriteHeader(401)

		return

	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	w.Write(data)
}

func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg.fileserverHits.Add(1)
		next.ServeHTTP(w, r)
	})
}

func (cfg *apiConfig) deleteChirp(w http.ResponseWriter, r *http.Request) {
	statusCode := 204
	bearerToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		fmt.Printf("Couldn't get bearer token: %s", err)
		w.WriteHeader(401)
		return
	}
	valid, err := auth.ValidateJWT(bearerToken, cfg.JWTSecret)
	if err != nil {
		log.Printf("User not logged in: %s", err)

		w.WriteHeader(401)
		return
	}
	idString := r.PathValue("chirpID")
	getChirpUUID, err := uuid.Parse(idString)
	if err != nil {
		log.Printf("Invalid value: %s", err)
		w.WriteHeader(401)
		return
	}
	getChirp, err := cfg.dbQueries.GetChirp(r.Context(), getChirpUUID)
	if err != nil {
		fmt.Printf("Chirp doesn't exist or invalid id: %s", err)
		w.WriteHeader(404)
		return
	}
	if valid != getChirp.UserID {
		fmt.Printf("User not authenticated: %s", err)
		w.WriteHeader(403)
		return
	}

	err = cfg.dbQueries.DeleteChirp(r.Context(), database.DeleteChirpParams{getChirpUUID, valid})
	if err != nil {
		fmt.Printf("Could not delete chirp: %s", err)
		w.WriteHeader(404)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
}

func (cfg *apiConfig) postUpgradeToRed(w http.ResponseWriter, r *http.Request) {
	statusCode := 204
	authHead, err := auth.GetAPIKey(r.Header)
	if err != nil {
		fmt.Printf("malformed or invalid header: %s", err)
		w.WriteHeader(401)
		return
	}

	if authHead != cfg.PolkaKey {
		w.WriteHeader(401)
		return
	}

	type event struct {
		Event string `json:"event"`
		Data  struct {
			UserID uuid.UUID `json:"user_id"`
		} `json:"data"`
	}
	params := event{}
	decoder := json.NewDecoder(r.Body)
	err = decoder.Decode(&params)
	if err != nil {
		fmt.Printf("Error decoding json body: %s", err)
		w.WriteHeader(404)
		return
	}

	if params.Event != "user.upgraded" {
		fmt.Printf("Not the right type of event")
		w.WriteHeader(204)
		return
	} else {
		err := cfg.dbQueries.UpgradeUserToRed(r.Context(), params.Data.UserID)
		if err != nil {
			fmt.Printf("Failed to upgrade user: %s", err)
			w.WriteHeader(404)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(statusCode)
	}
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
