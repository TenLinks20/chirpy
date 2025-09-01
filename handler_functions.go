package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type chirp struct {
		Body string `json:"body"`
	}

type chirpErr struct {
	Error string `json:"error"`
}

type params struct {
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
			respondWithError(w, 403, "forbidden from access")
		}
		cfg.dbQueries.ResetUsers(r.Context())
		w.WriteHeader(http.StatusOK)
		cfg.fileserverHits.Store(0)
	}

func healthzHandler(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}


func valiadateChirpHandler(w http.ResponseWriter, r *http.Request) {

	var newChirp chirp
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&newChirp); err != nil {
		respondWithError(w, 500, "something went wrong")
		return
	}

	chars := []rune(newChirp.Body)
	if len(chars) > 140 {
		respondWithError(w, 400, "chirp is too long")
		return
	}

	cleanedMsg := removeProfanity(newChirp.Body)
	cleanedBody := struct{Cb string `json:"cleaned_body"`}{Cb: cleanedMsg,}
	respondWithJSON(w, 200, cleanedBody)
}

func (cfg *apiConfig) createUserHandler(w http.ResponseWriter, r *http.Request) {
	var p params
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&p); err != nil {
		respondWithError(w, 400, "fill the required fields")
		return
	}

	dbUser, err := cfg.dbQueries.CreateUser(r.Context(), p.Email)
	if err != nil {
		respondWithJSON(w, 500, "something went wrong")
	}
	
	user := createUserFromDbUser(&dbUser)
	respondWithJSON(w, 201, user)
}
