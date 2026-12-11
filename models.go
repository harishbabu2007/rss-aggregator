package main

import (
	"time"

	"database/sql"

	"github.com/google/uuid"
	"github.com/harishbabu2007/rss-aggregator/internal/database"
)



type User struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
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
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Name      string    `json:"name"`
	Url       string    `json:"url"`
	UserID    uuid.UUID `json:"user_id"`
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


type FeedFollows struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	UserID    uuid.UUID `json:"user_id"`
	FeedID    uuid.UUID `json:"feed_id"`
}

func databaseFeedFollowToFeedFollow(feed_follow database.FeedFollow) FeedFollows {
	return FeedFollows{
		ID: feed_follow.ID,
		CreatedAt: feed_follow.CreatedAt,
		UpdatedAt: feed_follow.UpdatedAt,
		UserID: feed_follow.UserID,
		FeedID: feed_follow.FeedID,
	}
}

func databaseFeedFollowsToFeedFollows(feed_follows []database.FeedFollow) []FeedFollows {
	rv := make([]FeedFollows, len(feed_follows))

	for i, dbFeedFollow := range feed_follows {
		rv[i] = FeedFollows{
			ID: dbFeedFollow.ID,
			CreatedAt: dbFeedFollow.CreatedAt,
			UpdatedAt: dbFeedFollow.UpdatedAt,
			UserID: dbFeedFollow.UserID,
			FeedID: dbFeedFollow.FeedID,
		}
	}

	return rv
}



type Post struct {
	ID          uuid.UUID       `json:"id"`
	CreatedAt   time.Time		`json:"created_at"`
	UpdatedAt   time.Time		`json:"updated_at"`
	Title       string			`json:"title"`
	Description sql.NullString	`json:"description"`
	PublishedAt time.Time		`json:"published_at"`
	Url         string			`json:"url"`
	FeedID      uuid.UUID		`json:"feed_id"`
}

func databasePostsToPosts(dbPosts []database.Post) []Post {
	posts := make([]Post, len(dbPosts))

	for i, dbPost := range dbPosts {
		posts[i] = Post{
			ID: dbPost.ID,
			CreatedAt: dbPost.CreatedAt,
			UpdatedAt: dbPost.UpdatedAt,
			Title: dbPost.Title,
			Description: dbPost.Description,
			PublishedAt: dbPost.PublishedAt,
			Url: dbPost.Url,
			FeedID: dbPost.FeedID,
		}
	}

	return posts
}