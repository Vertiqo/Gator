package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/vertiqo/gator/internal/database"
)

func handlerUnfollow(s *state, cmd command, user database.User) error {

	if len(cmd.args) != 1 {
		return errors.New("usage: unfollow <url>")
	}
	feed, err := s.db.GetFeedByUrl(context.Background(), cmd.args[0])
	if err != nil {
		return fmt.Errorf("no feed with that url: %w", err)
	}
	params := database.UnfollowParams{UserID: user.ID, FeedID: feed.ID}

	err = s.db.Unfollow(context.Background(), params)
	if err != nil {
		return fmt.Errorf("unfollow failed: %w", err)
	}
	fmt.Printf("%s unfollowed\n", feed.Name)
	return nil

}
