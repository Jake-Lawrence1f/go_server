package main

import(
	"net/http"
	"github.com/google/uuid"
    "github.com/Jake-Lawrence1f/chirpy_refresh/internal/auth"
	database "github.com/Jake-Lawrence1f/chirpy_refresh/internal/database"
)

func (cfg *apiConfig) deleteChirpHandler(w http.ResponseWriter, r *http.Request) {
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
	idStr := r.PathValue("chirpID")
	id, err := uuid.Parse(idStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid chirp ID", err)
		return 
	}
	dbChirp, err := cfg.queries.GetChirp(r.Context(), id)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Chirp not found", err)
		return
	}

	if dbChirp.UserID != userID { 
		respondWithError(w, http.StatusForbidden, "Cannot delete chirp", nil)
		return 
	}
	params := database.DeleteChirpParams{
		ID:		id,
		UserID:	userID,
	}

	_, err = cfg.queries.DeleteChirp(r.Context(), params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to delete chirp, server error", err)
		return 
	}
	w.WriteHeader(http.StatusNoContent)
	return
}