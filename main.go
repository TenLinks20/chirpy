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
}

func main() {
	godotenv.Load()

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
	}

	mux := http.NewServeMux()
	
	srv := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}

	rootHandler := http.StripPrefix("/app", http.FileServer(http.Dir(".")))
	mux.Handle("/app/", apiCfg.middlewareMetricsInc(rootHandler))

	mux.Handle("GET /api/healthz", http.StripPrefix("/api", http.HandlerFunc(healthzHandler)))
	mux.Handle("POST /api/validate_chirp", http.StripPrefix("/api", http.HandlerFunc(valiadateChirpHandler)))
	mux.Handle("POST /api/users", http.StripPrefix("/api", http.HandlerFunc(apiCfg.createUserHandler)))

	mux.Handle("GET /admin/metrics", http.StripPrefix("/admin", http.HandlerFunc(apiCfg.metricsHandler)))
	mux.Handle("POST /admin/reset", http.StripPrefix("/admin", http.HandlerFunc(apiCfg.resetHandler)))

	log.Printf("Serving on port: %s\n", port)
	log.Fatal(srv.ListenAndServe())
}

