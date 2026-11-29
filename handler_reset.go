package main

import (
	"context"
	"errors"
	"fmt"
)

func handlerReset(s *state, cmd command) error {
	if len(cmd.args) > 0 {
		return errors.New("reset does not take extra arguments")
	}
	err := s.db.DeleteUsers(context.Background())

	if err != nil {
		return fmt.Errorf("could not delete users: %w", err)
	}

	fmt.Println("Reset successful")
	return nil

}
