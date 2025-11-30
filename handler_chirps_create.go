package main

import (
	"encoding/json"
	auth "github.com/Jake-Lawrence1f/chirpy_refresh/internal/auth"
	database "github.com/Jake-Lawrence1f/chirpy_refresh/internal/database"
	"net/http"
	"strings"
)

func (cfg *apiConfig) createChirpHandler(w http.ResponseWriter, r *http.Request) {
	tokenStr, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", err)
		return
	}
	userID, err := auth.ValidateJWT(tokenStr, cfg.jwtSecret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	type parameters struct {
		Body string `json:"body"`
	}

	var params parameters
	if err := json.NewDecoder(r.Body).Decode(&params); err != nil {
		respondWithError(w, http.StatusBadRequest, "Couldn't decode parameters", err)
		return
	}

	bannedWords := []string{"kerfuffle", "sharbert", "fornax"}
	cleanedWords := []string{}
	splitWords := strings.Split(params.Body, " ")

	for _, splitWord := range splitWords {
		cmp := strings.ToLower(strings.Trim(splitWord, ".,!?;:)"))
		isBanned := false
		for _, banned := range bannedWords {
			if cmp == banned {
				isBanned = true
				break
			}
		}
		if isBanned {
			cleanedWords = append(cleanedWords, "****")
		} else {
			cleanedWords = append(cleanedWords, splitWord)
		}
	}
	joinWords := strings.Join(cleanedWords, " ")

	if len(joinWords) > 140 {
		respondWithError(w, http.StatusBadRequest, "Chirp is too long", nil)
		return
	}

	dbChirp, err := cfg.queries.CreateChirp(
		r.Context(),
		database.CreateChirpParams{
			Body:   joinWords,
			UserID: userID,
		},
	)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't create chirp", err)
		return
	}
	type response struct {
		chirpResp
	}

	respondWithJSON(w, http.StatusCreated, response{
		chirpResp: chirpResp {
			ID:        dbChirp.ID,
			CreatedAt: dbChirp.CreatedAt,
			UpdatedAt: dbChirp.UpdatedAt,
			Body:      dbChirp.Body,
			UserID:    dbChirp.UserID.String(),
		},
	})
}
