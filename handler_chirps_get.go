package main

import (
	"database/sql"
	"errors"
	"net/http"
	"sort"
	"github.com/google/uuid"
)

func (cfg *apiConfig) getChirpsHandler(w http.ResponseWriter, r *http.Request) {	
	rows, err := cfg.queries.GetChirps(r.Context())
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't get chirps", err)
		return
	}
	authorIDStr := r.URL.Query().Get("author_id")
	out := make([]chirpResp, 0, len(rows))

	queryParamValue := r.URL.Query().Get("sort")
	sortDirection := "asc"
	if queryParamValue == "desc" {
		sortDirection = "desc"
	}

	for _, ch := range rows {
		if authorIDStr != "" && ch.UserID.String() != authorIDStr {
			continue 
		}
		out = append(out, chirpResp{
			ID:        ch.ID,
			CreatedAt: ch.CreatedAt,
			UpdatedAt: ch.UpdatedAt,
			Body:      ch.Body,
			UserID:    ch.UserID.String(),
		})
	}	
	sort.Slice(out, func(i, j int) bool {
		if sortDirection == "desc" {
			return out[i].CreatedAt.After(out[j].CreatedAt)
		}
		return out[i].CreatedAt.Before(out[j].CreatedAt)
	})
	respondWithJSON(w, http.StatusOK, out)
}

func (cfg *apiConfig) getChirpHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("chirpID")
	id, err := uuid.Parse(idStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid chirp ID", err)
		return
	}
	chirp, err := cfg.queries.GetChirp(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			respondWithError(w, http.StatusNotFound, "Chirp not found", err)
			return
		}
		respondWithError(w, http.StatusInternalServerError, "Couldn't get chirp", err)	
		return
	}
	type response struct {
		chirpResp
	}
	respondWithJSON(w, http.StatusOK, response{
		chirpResp: chirpResp{
			ID:        chirp.ID,
			CreatedAt: chirp.CreatedAt,
			UpdatedAt: chirp.UpdatedAt,
			Body:      chirp.Body,
			UserID:    chirp.UserID.String(),
		},
	})
}
