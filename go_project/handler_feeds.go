package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	// "github.com/silentshaikh/rss_aggregator/internal/auth"
	"github.com/silentshaikh/rss_aggregator/internal/database"
)

func (cfg *apiConfig) handlerCreateFeed(w http.ResponseWriter, r *http.Request, user database.User) {
	type parameters struct {
		UserName string `json:"username"`
		URL string `json:"url"`
	}
	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)

	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Error Parsing JSON : %v", err))
		return
	}
	fmt.Printf("Parsed params: %v\n", params) // Debug
	feed, err := cfg.DB.CreateFeed(r.Context(), database.CreateFeedParams{
		ID:uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		Username: params.UserName,
		Theurl: params.URL,
		UserID: user.ID,
	})
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Couldn't create user : %v", err))
		return
	}
	respondWithJson(w, 201, feed)
}


func (cfg *apiConfig) handlerGetFeed(w http.ResponseWriter, r *http.Request) {
	
	feeds, err := cfg.DB.GetFeed(r.Context())
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Couldn't get feeds : %v", err))
		return
	}
	respondWithJson(w, 201, feeds)
}
