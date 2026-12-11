package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/harishbabu2007/rss-aggregator/internal/database"
)

func (apiCfg *apiConfig) handlerCreateFeed(w http.ResponseWriter, r *http.Request, user database.User) {
	type parameters struct {
		Name string `json:"name"`
		Url string `json:"url"`
	}

	decoder := json.NewDecoder(r.Body) 
	params := parameters{}
	err := decoder.Decode(&params)
	if (err != nil) {
		respondWithError(w, 400, fmt.Sprintf("error parsing json: %v", err))
		return
	}


	feed, err := apiCfg.DB.CreateFeed(r.Context(), database.CreateFeedParams{
		ID: uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		Name: params.Name,
		UserID: user.ID,
		Url: params.Url,
	})

	if (err != nil) {
		respondWithError(w, 400, fmt.Sprintf("could not create feed %v", err))
		return
	}


	respondWithJSON(w, 200, databaseFeedToFeed(feed)) 
}



func (apiCfg *apiConfig) handlerGetFeeds(w http.ResponseWriter, r *http.Request) {
	feeds, err := apiCfg.DB.GetFeeds(r.Context())
	if (err != nil) {
		respondWithError(w, 400, fmt.Sprintf("could not get feeds: %v", err))
	}

	respondWithJSON(w, 201, databaseFeedsToFeeds(feeds))
}
