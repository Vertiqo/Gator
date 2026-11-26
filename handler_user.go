package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/vertiqo/gator/internal/database"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) < 1 {
		return errors.New("invalid or missing username")
	}
	username := cmd.args[0]

	receivedUser, err := s.db.GetUser(context.Background(), username)
	if err != nil {
		return err
	}
	err = s.cfg.SetUser(receivedUser.Name)
	if err != nil {
		return err
	}
	fmt.Printf("Username set to: %v\n", username)
	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.args) < 1 {
		return errors.New("invalid or missing username")
	}
	username := cmd.args[0]

	params := database.CreateUserParams{Name: username, ID: uuid.New(), CreatedAt: time.Now(), UpdatedAt: time.Now()}

	createdUser, err := s.db.CreateUser(context.Background(), params)
	if err != nil {
		return err
	}
	err = s.cfg.SetUser(createdUser.Name)
	if err != nil {
		return err
	}

	fmt.Printf("Username set to: %v\n", createdUser.Name)
	return nil

}
