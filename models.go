package main

import (
	"time"

	"github.com/google/uuid"
	"github.com/harishbabu2007/rss-aggregator/internal/database"
)



type User struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_ad"`
	UpdatedAt time.Time `json:"updated_ad"`
	Name      string    `json:"name"`
	ApiKey    string    `json:"api_key"`
}

func databaseUserToUser(user database.User) User {
	return User{
		ID: user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Name: user.Name,
		ApiKey: user.ApiKey,
	}
}


type Feed struct {
	ID        uuid.UUID
	CreatedAt time.Time
	UpdatedAt time.Time
	Name      string
	Url       string
	UserID    uuid.UUID
}

func databaseFeedToFeed(feed database.Feed) Feed {
	return Feed{
		ID: feed.ID,
		CreatedAt: feed.CreatedAt,
		UpdatedAt: feed.UpdatedAt,
		Name: feed.Name,
		Url: feed.Url,
		UserID: feed.UserID,
	}
}

func databaseFeedsToFeeds(feeds []database.Feed) []Feed {
	feeds_rv := make([]Feed, len(feeds))

	for i, dbFeed := range feeds {
		feeds_rv[i] = Feed{
			ID: dbFeed.ID,
			CreatedAt: dbFeed.CreatedAt,
			UpdatedAt: dbFeed.UpdatedAt,
			Name: dbFeed.Name,
			Url: dbFeed.Url,
			UserID: dbFeed.UserID,
		}
	}

	return feeds_rv
}