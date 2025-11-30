package main

import(
	"encoding/json"
	"database/sql"
	"errors"
	"net/http"
	"github.com/Jake-Lawrence1f/chirpy_refresh/internal/auth"


	"github.com/google/uuid"
)

type parameters struct {
	Event	string	`json:"event"`
	Data struct {
		UserID	uuid.UUID	`json:"user_id"`
	} `json:"data"`
}

func (cfg *apiConfig) userUpgradeHandler(w http.ResponseWriter, r *http.Request) {
	apiKey, err := auth.GetAPIKey(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Couldn't get API key", nil)
		return 
	}
	if apiKey != cfg.polkaKey {
		w.WriteHeader(http.StatusUnauthorized)
		return 
	}
	
	var params parameters

	decoder := json.NewDecoder(r.Body)
	err = decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters", err)
		return 
	}
	if params.Event != "user.upgraded" {
		w.WriteHeader(http.StatusNoContent)
		return 
	}
	_, err = cfg.queries.UpgradeToChirpyRed(r.Context(), params.Data.UserID) 
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				respondWithError(w, http.StatusNotFound, "Couldn't find user", err)
				return 
		}
	respondWithError(w, http.StatusInternalServerError, "Couldn't update user", err)
	return 
	}
	w.WriteHeader(http.StatusNoContent)
	return 
	}


