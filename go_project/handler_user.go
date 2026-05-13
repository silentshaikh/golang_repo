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

func (cfg *apiConfig) handlerCreateUser(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		UserName string `json:"username"`
	}
	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)

	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Error Parsing JSON : %v", err))
		return
	}
	fmt.Printf("Parsed params: %v\n", params) // Debug
	user, err := cfg.DB.CreateUser(r.Context(), database.CreateUserParams{
		ID:uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		Username: params.UserName,
	})
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Couldn't create user : %v", err))
		return
	}
	respondWithJson(w, 201, user)
}

func (cfg *apiConfig) handlerGetUser(w http.ResponseWriter, r *http.Request,user database.User) {
	
	respondWithJson(w,200,user)

}