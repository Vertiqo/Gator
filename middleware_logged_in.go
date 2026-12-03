package main

import (
	"context"
	"fmt"

	"github.com/vertiqo/gator/internal/database"
)

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, cmd command) error {
		currentUserName := s.cfg.CurrentUser
		currentUser, err := s.db.GetUser(context.Background(), currentUserName)
		if err != nil {
			return fmt.Errorf("couldnt receive the current user %w\n", err)
		}
		return handler(s, cmd, currentUser)

	}

}
