package main

import (
	"context"
	"fmt"

	"github.com/vertiqo/gator/internal/database"
)

func handlerFollowing(s *state, cmd command, user database.User) error {

	feeds, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return fmt.Errorf("couldnt receive feeds for given user: %w", err)
	}
	if len(feeds) == 0 {
		fmt.Println("You are not following any feeds yet")
		return nil
	}
	for _, feed := range feeds {
		fmt.Printf("%s\n", feed.FeedName)
	}
	return nil

}
