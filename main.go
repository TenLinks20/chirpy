package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync/atomic"
)

type apiConfig struct {
	fileserverHits atomic.Int32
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
		w.WriteHeader(http.StatusOK)
		cfg.fileserverHits.Store(0)
	}

func healthzHandler(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}


func valiadateChirpHandler(w http.ResponseWriter, r *http.Request) {

	type chirp struct {
		Body string `json:"body"`
	}

	type chirpErr struct {
		Error string `json:"error"`
	}

	var newChirp chirp
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&newChirp); err != nil {
		respBody := chirpErr{
			Error: "Something went wrong",
		}
		data, err := json.Marshal(&respBody)
		if err != nil {
			log.Printf("Error marshalling JSON: %s", err)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(500)
		w.Write(data)
		return
	}

	chars := []rune(newChirp.Body)
	if len(chars) > 140 {
		respBody := chirpErr{
			Error: "Chirp is too long",
		}

		data, err := json.Marshal(&respBody)
		if err != nil {
			log.Printf("Error marshalling JSON: %s", err)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(400)
		w.Write(data)
		return
	}

	respBody := struct{Valid bool `json:"valid"`}{Valid: true,}
	data, err := json.Marshal(&respBody)
	if err != nil {
		log.Printf("Error marshalling JSON: %s", err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	w.Write(data)
}


func main() {
	const port = "8080"

	apiCfg := &apiConfig{}

	mux := http.NewServeMux()
	
	srv := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}

	rootHandler := http.StripPrefix("/app", http.FileServer(http.Dir(".")))
	mux.Handle("/app/", apiCfg.middlewareMetricsInc(rootHandler))

	mux.Handle("GET /api/healthz", http.StripPrefix("/api", http.HandlerFunc(healthzHandler)))
	mux.Handle("POST /api/validate_chirp", http.StripPrefix("/api", http.HandlerFunc(valiadateChirpHandler)))

	mux.Handle("GET /admin/metrics", http.StripPrefix("/admin", http.HandlerFunc(apiCfg.metricsHandler)))
	mux.Handle("POST /admin/reset", http.StripPrefix("/admin", http.HandlerFunc(apiCfg.resetHandler)))

	log.Printf("Serving on port: %s\n", port)
	log.Fatal(srv.ListenAndServe())
}

