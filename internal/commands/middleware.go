package commands

import (
	"context"
	"fmt"

	"blogaggregator/internal/database"
)

var errNotLoggedIn = fmt.Errorf("no user is currently logged in")

func middlewareLoggedIn(
	handler func(s *state, cmd command, user database.User) error,
) func(*state, command) error {
	return func(s *state, cmd command) error {
		if s.cfg.CurrentUserName == "" {
			return errNotLoggedIn
		}

		user, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
		if err != nil {
			return err
		}

		return handler(s, cmd, user)
	}
}