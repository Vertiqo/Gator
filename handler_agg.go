package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/vertiqo/gator/internal/database"
)

func handlerAgg(s *state, cmd command) error {
	if len(cmd.args) < 1 {
		return errors.New("agg requires an intervall")
	}
	intervall, err := time.ParseDuration(cmd.args[0])
	if err != nil {
		return fmt.Errorf("couldnt set intervall %w", err)
	}
	fmt.Printf("Collecting feeds every %v\n", intervall)

	ticker := time.NewTicker(intervall)
	for ; ; <-ticker.C {
		scrapeFeeds(s)
	}
}

func scrapeFeeds(s *state) {
	feed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		log.Printf("error getting next feed: %v", err)
		return
	}
	err = s.db.MarkFeedFetched(context.Background(), feed.ID)
	if err != nil {
		log.Printf("error updating the feeds timestamp: %v", err)
		return
	}
	rss, err := fetchFeed(context.Background(), feed.Url)
	if err != nil {
		log.Printf("error getting feed under this url: %v", err)
		return
	}
	for _, rssfeed := range rss.Channel.Item {

		description := sql.NullString{
			String: rssfeed.Description,
			Valid:  rssfeed.Description != "",
		}
		publishedAt := sql.NullTime{}
		publishedAtTime, err := time.Parse(time.RFC1123Z, rssfeed.PubDate)
		if err == nil {
			publishedAt = sql.NullTime{
				Time:  publishedAtTime,
				Valid: true,
			}

		}

		params := database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			Title:       rssfeed.Title,
			Url:         rssfeed.Link,
			Description: description,
			PublishedAt: publishedAt,
			FeedID:      feed.ID,
		}
		_, err = s.db.CreatePost(context.Background(), params)
		if err != nil {
			if strings.Contains(err.Error(), "duplicate key value violates unique constraint") {
				continue // Ignore duplicates and move on to the next item
			}
			log.Printf("Couldnt create post: %v", err)
			continue
		}
	}
}
