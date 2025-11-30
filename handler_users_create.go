package main

import (
	"encoding/json"
	"github.com/Jake-Lawrence1f/chirpy_refresh/internal/auth"
	database "github.com/Jake-Lawrence1f/chirpy_refresh/internal/database"
	"log"
	"net/http"
)

func (cfg *apiConfig) createUser(w http.ResponseWriter, r *http.Request) {
	type req struct {
		Password string `json:"password"`
		Email    string `json:"email"`
	}
	var body req

	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		respondWithError(w, http.StatusBadRequest, "Something went wrong", err)
		return
	}

	hash, err := auth.HashPassword(body.Password)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Something went wrong", err)
		return 
	}

	dbUser, err := cfg.queries.CreateUser(r.Context(), database.CreateUserParams{
		Email:          body.Email,
		HashedPassword: hash,
	})

	if err != nil {
		log.Println("CreateUser error:", err)
		respondWithError(w, http.StatusBadRequest, "Something went wrong", err)
		return
	}

	type response struct {
		User
	}

	respondWithJSON(w, http.StatusCreated, response{
		User: User{
			ID:        		dbUser.ID,
			CreatedAt: 		dbUser.CreatedAt,
			UpdatedAt: 		dbUser.UpdatedAt,
			Email:     		dbUser.Email,
			IsChirpyRed:	dbUser.IsChirpyRed.Bool,
		},
	})
}
