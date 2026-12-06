package main

import (
	"context"
	"fmt"
	"strconv"

	"github.com/vertiqo/gator/internal/database"
)

func handlerBrowse(s *state, cmd command, user database.User) error {

	limit := 2
	if len(cmd.args) == 1 {
		specifiedLimit, err := strconv.Atoi(cmd.args[0])
		if err != nil {
			return fmt.Errorf("invalid limit: %w", err)
		}
		limit = specifiedLimit
	}

	posts, err := s.db.GetPostsForUser(context.Background(), database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  int32(limit),
	})
	if err != nil {
		return fmt.Errorf("couldn't get posts for user: %w", err)
	}

	for _, post := range posts {
		fmt.Printf("%s\n", post.Title)
		fmt.Printf("Link: %s\n", post.Url)
		fmt.Printf("Description: %s\n", post.Description.String)
		fmt.Println("---")

	}
	return nil

}
