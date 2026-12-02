package main

import (
	"context"
	"fmt"
)

func handlerFollowing(s *state, cmd command) error {

	currentUserName := s.cfg.CurrentUser
	currentUser, err := s.db.GetUser(context.Background(), currentUserName)
	if err != nil {
		return fmt.Errorf("couldnt receive saved user: %w\n", err)
	}

	feeds, err := s.db.GetFeedFollowsForUser(context.Background(), currentUser.ID)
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
