package main

import (
	"context"
	"errors"
	"fmt"
)

func handlerAgg(s *state, cmd command) error {
	if len(cmd.args) > 0 {
		return errors.New("agg does not take extra arguments")
	}

	feed, err := fetchFeed(context.Background(), "https://www.wagslane.dev/index.xml")
	if err != nil {
		return fmt.Errorf("couldnt fetch feed %w", err)
	}
	fmt.Printf("%+v\n", feed)
	return nil
}
