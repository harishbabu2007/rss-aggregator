package main

import (
	"fmt"
	"net/http"

	"github.com/harishbabu2007/rss-aggregator/internal/auth"
	"github.com/harishbabu2007/rss-aggregator/internal/database"
)


type authedHandler func(http.ResponseWriter, *http.Request, database.User)

func (cfg *apiConfig) middlewareAuth(handler authedHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		apikey, err := auth.GetAPIKey(r.Header)
		if (err != nil) {
			respondWithError(w, 403, fmt.Sprintf("auth err: %v", err))
		}

		user, err := cfg.DB.GetUserByApiKey(r.Context(), apikey)
		if (err != nil) {
			respondWithError(w, 400, fmt.Sprintf("could not fetch user: %v", err))
		}

		handler(w, r, user)
	}
}