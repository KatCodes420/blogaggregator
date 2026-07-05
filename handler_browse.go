package main

import (
	"context"
	"fmt"
	"strconv"

	"blogaggregator/internal/database"
)
func handlerBrowse(s *state, cmd command, user database.User) error {
	limit := 2

	if len(cmd.args) > 0 {
		l, err := strconv.Atoi(cmd.args[0])
		if err != nil {
			return fmt.Errorf("invalid limit")
		}
		limit = l
	}

	posts, err := s.db.GetPostsForUser(context.Background(), database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  int32(limit),
	})
	if err != nil {
		return err
	}

	for _, p := range posts {
		fmt.Println("-----")
		fmt.Println("Title:", p.Title)
		fmt.Println("URL:", p.Url)
		fmt.Println("Desc:", p.Description)
	}

	return nil
}