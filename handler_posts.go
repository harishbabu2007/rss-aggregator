package main

import (
	"log"
	"net/http"

	"github.com/harishbabu2007/rss-aggregator/internal/database"
)


func (apiCfg *apiConfig) handlerGetPostsForUser(w http.ResponseWriter, r *http.Request, user database.User) {
	posts, err := apiCfg.DB.GetPostsForUsers(r.Context(), database.GetPostsForUsersParams{
		UserID: user.ID,
		Limit: 10,
	})

	if (err != nil) {
		log.Fatal("error fetching posts,", err)
	}

	respondWithJSON(w, 200, databasePostsToPosts(posts))
}