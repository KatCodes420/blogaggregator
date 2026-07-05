package main

import (
    "context"
    "fmt"
    "time"

    "github.com/google/uuid"

    "blogaggregator/internal/config"
    "blogaggregator/internal/database"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) < 1 {
		return fmt.Errorf("username required")
	}

	name := cmd.args[0]

	_, err := s.db.GetUser(context.Background(), name)
	if err != nil {
		return fmt.Errorf("user does not exist")
	}

	s.cfg.CurrentUserName = name
	_ = config.Write(s.cfg)

	fmt.Println("logged in as:", name)
	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.args) < 1 {
		return fmt.Errorf("username required")
	}

	name := cmd.args[0]
	now := time.Now()

	_, err := s.db.CreateUser(context.Background(), database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: now,
		UpdatedAt: now,
		Name:      name,
	})
	if err != nil {
		fmt.Println("user already exists")
		return nil
	}

	fmt.Println("created user:", name)
	s.cfg.CurrentUserName = name
_ = config.Write(s.cfg)
	return nil
}