package main

import (
	"encoding/json"
	"github.com/Jake-Lawrence1f/chirpy_refresh/internal/auth"
	"github.com/Jake-Lawrence1f/chirpy_refresh/internal/database"
	"log"
	"net/http"
)

func (cfg *apiConfig) handlerUsersUpdate(w http.ResponseWriter, r *http.Request) {
	tokenStr, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Couldn't get access token", err)
		return
	}
	userID, err := auth.ValidateJWT(tokenStr, cfg.jwtSecret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Invalid access token", err)
		return
	}
	type parameters struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	var req parameters
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println("decode error:", err)
		respondWithError(w, http.StatusUnauthorized, "Invalid credentials", err)
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't hash password", err)
		return
	}
	dbUser, err := cfg.queries.UpdateUser(r.Context(), database.UpdateUserParams{
		Email:          req.Email,
		HashedPassword: hash,
		ID:             userID,
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't update user", err)
		return
	}

	type response struct {
		User
	}

	respondWithJSON(w, http.StatusOK, response{
		User: User{
			ID:        		dbUser.ID,
			CreatedAt: 		dbUser.CreatedAt,
			UpdatedAt: 		dbUser.UpdatedAt,
			Email:     		dbUser.Email,
			IsChirpyRed:	dbUser.IsChirpyRed.Bool,
		},
	})
}
