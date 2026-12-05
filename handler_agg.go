package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"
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
	for _, title := range rss.Channel.Item {
		fmt.Println(title.Title)
	}

}
