package main

import (
	"net/http"
	"fmt"
	"sync/atomic"
	"encoding/json"
	"strings"
	
	_ "github.com/lib/pq"
)

type apiConfig struct {
	fileserverHits atomic.Int32
}
type errResp struct {
	Error string `json:"error"`
}

type okResp struct {
	CleanedBody string `json:"cleaned_body"`
}

func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg.fileserverHits.Add(1)
		next.ServeHTTP(w, r)
	})
}

func (cfg *apiConfig) metricsHandler(w http.ResponseWriter, r *http.Request) {
	hits := cfg.fileserverHits.Load()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	html := fmt.Sprintf(`<html>
  <body>
    <h1>Welcome, Chirpy Admin</h1>
    <p>Chirpy has been visited %d times!</p>
  </body>
</html>`, hits)

	w.Write([]byte(html))
}

func (cfg *apiConfig) resetHandler(w http.ResponseWriter, r *http.Request) {
	cfg.fileserverHits.Store(0)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func (cfg *apiConfig) validateChirpHandler(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Body string `json:"body"`
	}
	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)

	if err != nil {
		resp, _ := json.Marshal(errResp{Error: "Something went wrong"})
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(400)
		w.Write(resp)
		return 
	}
	if len(params.Body) > 140 {
		resp, _ := json.Marshal(errResp{Error: "Chirp is too long"})
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusBadRequest)
		w.Write(resp)
		return
	}
		bannedWords := []string{"kerfuffle", "sharbert", "fornax"}
		cleanedWords := []string{}
		splitWords := strings.Split(params.Body, " ")
	
		for _, splitWord := range splitWords {
		formatLower := strings.ToLower(splitWord)
		isBanned := false
			for _, banned := range bannedWords {
				if formatLower == banned {
					isBanned = true
					break
				}
		} 
		if isBanned == true {
			cleanedWords = append(cleanedWords, "****")
		} else {
		cleanedWords = append(cleanedWords, splitWord)
		}
	}
		joinWords := strings.Join(cleanedWords, " ")
		resp, _ := json.Marshal(okResp{CleanedBody: joinWords})
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(200)
		w.Write(resp)
}

func main() {
	mux := http.NewServeMux()
	fs := http.FileServer(http.Dir("."))
	apiCfg := &apiConfig{}

	mux.Handle("GET /app/", apiCfg.middlewareMetricsInc(http.StripPrefix("/app", fs)))
	mux.Handle("GET /admin/metrics", http.HandlerFunc(apiCfg.metricsHandler))
	mux.Handle("POST /admin/reset", http.HandlerFunc(apiCfg.resetHandler))
	mux.Handle("POST /api/validate_chirp", http.HandlerFunc(apiCfg.validateChirpHandler))

	mux.HandleFunc("GET /api/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	srv := http.Server{
		Addr:   ":8080",
		Handler: mux, 
	}

	if err := srv.ListenAndServe(); err != nil {
		panic(err)
	}
}
