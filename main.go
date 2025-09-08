package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"sync/atomic"
	
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/TenLinks20/chirpy/internal/database"
)

type apiConfig struct {
	fileserverHits atomic.Int32
	dbQueries *database.Queries
	platform string
	tokenSecret string
}

func main() {
	godotenv.Load()

	ts := os.Getenv("TOKEN_SECRET")
	if ts == "" {
		log.Fatal("secret must be set")
	}

	platform := os.Getenv("PLATFORM")
	if platform == "" {
		log.Fatal("platorm must be set")
	}

	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		log.Fatal("connection string needed")
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal("unable to open database")
	}
	dbQueries := database.New(db)

	const port = "8080"

	apiCfg := &apiConfig{
		fileserverHits: atomic.Int32{},
		dbQueries: dbQueries,
		platform: platform,
		tokenSecret: ts,
	}

	mux := http.NewServeMux()
	
	srv := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}

	rootHandler := http.StripPrefix("/app", http.FileServer(http.Dir(".")))
	mux.Handle("/app/", apiCfg.middlewareMetricsInc(rootHandler))

	mux.Handle("GET /api/healthz", http.StripPrefix("/api", http.HandlerFunc(healthzHandler)))
	mux.Handle("GET /api/chirps/{chirpID}", http.StripPrefix("/api", http.HandlerFunc(apiCfg.getChirpHandler)))
	mux.Handle("GET /api/chirps", http.StripPrefix("/api", http.HandlerFunc(apiCfg.getAllChirpsHandler)))
	
	mux.Handle("POST /api/chirps", http.StripPrefix("/api", http.HandlerFunc(apiCfg.newChirpHandler)))
	mux.Handle("POST /api/users", http.StripPrefix("/api", http.HandlerFunc(apiCfg.createUserHandler)))
	mux.Handle("POST /api/login", http.StripPrefix("/api", http.HandlerFunc(apiCfg.loginHandler)))

	mux.Handle("GET /admin/metrics", http.StripPrefix("/admin", http.HandlerFunc(apiCfg.metricsHandler)))
	mux.Handle("POST /admin/reset", http.StripPrefix("/admin", http.HandlerFunc(apiCfg.resetHandler)))

	log.Printf("Serving on port: %s\n", port)
	log.Fatal(srv.ListenAndServe())
}

