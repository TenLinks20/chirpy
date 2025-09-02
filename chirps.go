package main

import (
	"time"
	"github.com/google/uuid"
	"github.com/TenLinks20/chirpy/internal/database"
)

type Chirp struct {
	ID        uuid.UUID    `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Body      string    `json:"body"`
	UserID    uuid.UUID    `json:"user_id"`
}

func createChirpFromDbChirp(dbChirp *database.Chirp) Chirp {
	chirp := Chirp{
		ID: dbChirp.ID,
		CreatedAt: dbChirp.CreatedAt,
		UpdatedAt: dbChirp.UpdatedAt,
		Body: dbChirp.Body,
		UserID: dbChirp.UserID,
	}
	return chirp
}