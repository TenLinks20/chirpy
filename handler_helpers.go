package main

import (
	"net/http"
	"encoding/json"
	"log"
	"strings"
)

func respondWithError(w http.ResponseWriter, code int, msg string) {
	respBody := chirpErr{
			Error: msg,
		}

		data, err := json.Marshal(&respBody)
		if err != nil {
			log.Printf("Error marshalling JSON: %s", err)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		w.Write(data)
}


func respondWithJSON(w http.ResponseWriter, code int, payload any) {
	data, err := json.Marshal(&payload)
		if err != nil {
			log.Printf("Error marshalling JSON: %s", err)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		w.Write(data)
}

func removeProfanity(msg string) string {
	words := strings.Fields(msg)
	normalized := strings.Fields(strings.ToLower(msg))

	for i := 0; i < len(words); i++ {
		switch normalized[i] {
		case "kerfuffle", "sharbert", "fornax":
			words[i] = "****"	
		}
	}
	cleaned := strings.Join(words, " ")
	return cleaned
}