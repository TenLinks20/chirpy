package main

import (
	"log"
	"net/http"
)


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

