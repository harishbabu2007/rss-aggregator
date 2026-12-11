package main

import (
	"context"
	"database/sql"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/harishbabu2007/rss-aggregator/internal/database"
)


func startScraping(
	db *database.Queries,
	concurrecy int,
	timeBetweenRequest time.Duration,
) {
	log.Printf("Scraping on %v goroutines every %s duration", concurrecy, timeBetweenRequest)

	ticker := time.NewTicker(timeBetweenRequest)

	for ; ; <-ticker.C {
		feeds, err := db.GetNextFeedsToFetch(
			context.Background(),
			int32(concurrecy),
		)
		if (err != nil) {
			log.Println("error fetching feeds: ", err);
			continue
		}

		wg := &sync.WaitGroup{}

		for _, feed := range feeds {
			wg.Add(1)

			go scrapeFeed(wg, db, feed)
		}
		wg.Wait()
	}
}


func scrapeFeed(wg *sync.WaitGroup, db *database.Queries, feed database.Feed) {
	defer wg.Done()

	_, err := db.MarkFeedAsFetched(context.Background(), feed.ID)
	if (err != nil) {
		log.Println("error marking feed as fetched: ", err);
		return
	}

	rssFeed, err := urlToFeed(feed.Url)
	if (err != nil) {
		log.Println("error fetching feed", err)
	}

	for _, item := range rssFeed.Channel.Item {
		description := sql.NullString{}
		if item.Description != "" {
			description.String = item.Description
			description.Valid = true
		}

		pub_at_time, err := time.Parse(time.RFC1123Z, item.PubDate)
		if (err != nil) {
			log.Printf("couldnt parase date %v, with err %v", item.PubDate, err)
		}

		_, err = db.CreatePost(context.Background(), database.CreatePostParams{
			ID: uuid.New(),
			CreatedAt: time.Now().UTC(),
			UpdatedAt: time.Now().UTC(),
			Title: item.Title,
			Description: description,
			PublishedAt: pub_at_time,
			Url: item.Link,
			FeedID: feed.ID,
		})
		if (err != nil) {
			if (strings.Contains(err.Error(), "duplicate key")) {
				continue
			}
			
			log.Printf("failed to create post with err, %v", err)
		}
	}

	log.Printf("Feed %s collected, %v posts found", feed.Name, len(rssFeed.Channel.Item))	
}