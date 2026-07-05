package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"blogaggregator/internal/database"
)

func scrapeFeeds(s *state) {
	feed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		fmt.Println("error getting feed:", err)
		return
	}

	_ = s.db.MarkFeedFetched(context.Background(), feed.ID)

	rss, err := fetchFeed(context.Background(), feed.Url)
	if err != nil {
		fmt.Println("error fetching feed:", err)
		return
	}

	for _, item := range rss.Channel.Item {
		now := time.Now()

		err := s.db.CreatePost(context.Background(), database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   now,
			UpdatedAt:   now,
			Title:       item.Title,
			Url:         item.Link,
			Description: sql.NullString{
	String: item.Description,
	Valid:  item.Description != "",
},
			FeedID:      feed.ID,
		})

		if err != nil {
			fmt.Println("skip post:", err)
			continue
		}

		fmt.Println("saved post:", item.Title)
	}
}

func handlerAgg(s *state, cmd command) error {
	if len(cmd.args) < 1 {
		return fmt.Errorf("time between requests required")
	}

	duration, err := time.ParseDuration(cmd.args[0])
	if err != nil {
		return err
	}

	fmt.Println("Collecting feeds every", duration)

	ticker := time.NewTicker(duration)
	defer ticker.Stop()

	for ; ; <-ticker.C {
		scrapeFeeds(s)
	}
}