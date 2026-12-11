package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi"
	"github.com/google/uuid"
	"github.com/harishbabu2007/rss-aggregator/internal/database"
)

func (apiCfg *apiConfig) handlerCreateFeedFollow(w http.ResponseWriter, r *http.Request, user database.User) {
	type parameters struct {
		FeedID uuid.UUID `json:"feed_id"`
	}

	decoder := json.NewDecoder(r.Body) 
	params := parameters{}
	err := decoder.Decode(&params)
	if (err != nil) {
		respondWithError(w, 400, fmt.Sprintf("error parsing json: %v", err))
		return
	}


	feed_follows, err := apiCfg.DB.CreateFeedFollows(r.Context(), database.CreateFeedFollowsParams{
		ID: uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		UserID: user.ID,
		FeedID: params.FeedID,
	})

	if (err != nil) {
		respondWithError(w, 400, fmt.Sprintf("could not create feed follow %v", err))
		return
	}


	respondWithJSON(w, 200, databaseFeedFollowToFeedFollow(feed_follows)) 
}


func (apiCfg *apiConfig) handlerGetFeedFollows(w http.ResponseWriter, r *http.Request, user database.User) {
	feed_follows, err := apiCfg.DB.GetFeedFollows(r.Context(), user.ID)
	if (err != nil) {
		respondWithError(w, 400, fmt.Sprintf("could not fetch feed follows %v", err))
		return
	}

	respondWithJSON(w, 200, databaseFeedFollowsToFeedFollows(feed_follows))
}

func (apiCfg *apiConfig) handlerDeleteFeedFollows(w http.ResponseWriter, r *http.Request, user database.User) {
	feed_follow_id_str := chi.URLParam(r, "feedFollowID")
	feed_follow_id, err := uuid.Parse(feed_follow_id_str)

	if (err != nil) {
		respondWithError(w, 400, fmt.Sprintf("could not parse feed follow id %v", err))
		return
	}

	err_del := apiCfg.DB.DeleteFeedFollows(r.Context(), database.DeleteFeedFollowsParams{
		ID: feed_follow_id,
		UserID: user.ID,
	})
	if (err_del != nil) {
		respondWithError(w, 400, fmt.Sprintf("error deleting feed follow %v", err))
		return
	}

	respondWithJSON(w, 200, struct{}{})
}