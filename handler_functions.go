package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"github.com/TenLinks20/chirpy/internal/auth"
	"github.com/TenLinks20/chirpy/internal/database"
	"github.com/google/uuid"
)

type chirpInfo struct {
		Body string `json:"body"`
		UserID string `json:"user_id"`
	}

type chirpErr struct {
	Error string `json:"error"`
}

type params struct {
    Password string
	Email string
}

func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	hf := func (w http.ResponseWriter, r *http.Request)  {
		cfg.fileserverHits.Add(1)
		next.ServeHTTP(w, r)
	}
	return http.HandlerFunc(hf)
}

func (cfg *apiConfig) metricsHandler(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "<html><body><h1>Welcome, Chirpy Admin</h1><p>Chirpy has been visited %d times!</p></body></html>", cfg.fileserverHits.Load())
	}

func (cfg *apiConfig) resetHandler(w http.ResponseWriter, r *http.Request) {
    if cfg.platform != "dev" {
        respondWithError(w, http.StatusForbidden, "forbidden from access")
        return
    }
    if err := cfg.dbQueries.Reset(r.Context()); err != nil {
        respondWithError(w, http.StatusInternalServerError, "reset failed: "+err.Error())
        return
    }
    cfg.fileserverHits.Store(0)
    w.WriteHeader(http.StatusOK)
}

func healthzHandler(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}


func (cfg *apiConfig) newChirpHandler(w http.ResponseWriter, r *http.Request) {
    var newChirp chirpInfo
    if err := json.NewDecoder(r.Body).Decode(&newChirp); err != nil {
        respondWithError(w, 400, "insert the required fields")
        return
    }

    cleanedMsg := removeProfanity(newChirp.Body)

    chars := []rune(cleanedMsg)
    if len(chars) > 140 {
        respondWithError(w, 400, "chirp is too long")
        return
    }
    if len(chars) == 0 {
        respondWithError(w, 400, "chirp body required")
        return
    }

    userID, err := uuid.Parse(newChirp.UserID)
    if err != nil {
        respondWithError(w, 400, "invalid user ID"+err.Error())
        return
    }

    cleanedChirp := database.NewChirpParams{
        Body:   cleanedMsg,
        UserID: userID,
    }

    dbChirp, err := cfg.dbQueries.NewChirp(r.Context(), cleanedChirp)
    if err != nil {
        respondWithError(w, 500, "db insert failed: "+err.Error())
        return
    }

	chirp := createChirpFromDbChirp(&dbChirp)
    respondWithJSON(w, 201, chirp)
}

func (cfg *apiConfig) getAllChirpsHandler(w http.ResponseWriter, r *http.Request) {
    dbChirps, err := cfg.dbQueries.GetAllChirps(r.Context())
    if err != nil {
        respondWithError(w, 500, "err getting from database"+err.Error())
        return
    }

    chirps := []Chirp{}
    for _, c := range dbChirps {
        chirp := createChirpFromDbChirp(&c)
        chirps = append(chirps, chirp)
    }

    respondWithJSON(w, 200, chirps)
}

func (cfg *apiConfig) getChirpHandler(w http.ResponseWriter, r *http.Request) {
    id := r.PathValue("chirpID")
    uid, err := uuid.Parse(id)
    if err != nil {
        respondWithError(w, 404, "id not found")
        return
    }
    
    dbChirp, err := cfg.dbQueries.GetChirp(r.Context(), uid)
    if err != nil {
        respondWithError(w, 404, "id not found")
        return
    }

    chirp := createChirpFromDbChirp(&dbChirp)
    respondWithJSON(w, 200, chirp)
}


func (cfg *apiConfig) createUserHandler(w http.ResponseWriter, r *http.Request) {
	var p params
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&p); err != nil {
		respondWithError(w, 400, "fill the required fields")
		return
	}

    hashedPw, err := auth.HashPassword(p.Password)
    if err != nil {
        respondWithJSON(w, 500, "internal issue")
    }

    newUser := database.CreateUserParams{
        Email: p.Email,
        HashedPassword: hashedPw,
    }

	dbUser, err := cfg.dbQueries.CreateUser(r.Context(), newUser)
	if err != nil {
		respondWithJSON(w, 500, "something went wrong"+err.Error())
		return
	}
	
	user := createUserFromDbUser(&dbUser)
	respondWithJSON(w, 201, user)
}

func (cfg *apiConfig) loginHandler(w http.ResponseWriter, r *http.Request) {
    var p params
    decoder := json.NewDecoder(r.Body)
    if err := decoder.Decode(&p); err != nil {
        respondWithError(w, 400, "fill in the required fields")
        return
    }

    dbUser, err := cfg.dbQueries.FindUser(r.Context(), p.Email)
    if err != nil {
        respondWithError(w, 401, "Incorrect email or password")
        return
    }

    if err := auth.CheckPasswordHash(p.Password, dbUser.HashedPassword); err != nil {
        respondWithError(w, 401, "Incorrect email or password")
        return 
    }

    user := createUserFromDbUser(&dbUser)
    respondWithJSON(w, 200, user)
}
