Blogaggregator

Blogaggregator is a command-line RSS feed aggregator written in Go.
It allows users to register accounts, follow RSS feeds, fetch posts, and browse content directly in the terminal.

Requirements:

Before installing and running Blogaggregator, you need:

Go 1.20+
PostgreSQL 14+

Make sure Postgres is running and you have a database created:

createdb blogaggregator
Installation:

Install the CLI globally using go install:

go install github.com/YOUR_USERNAME/YOUR_REPO_NAME@latest

This will build and install the Blogaggregator binary into your $GOPATH/bin.

Make sure this is in your PATH:

export PATH=$PATH:$(go env GOPATH)/bin

Configuration:

Blogaggregator uses a config file stored at:

~/.gatorconfig.json

Create it manually:

nano ~/.gatorconfig.json

Example config:

{
  "db_url": "postgres://postgres:postgres@localhost:5432/blogaggregator?sslmode=disable",
  "current_user_name": ""
}
Run it:

After installing, you can run commands using:

Blogaggregator <command>

During development you can also use:

go run .
User Commands
Register a new user
Blogaggregator register alice
Login as a user
Blogaggregator login alice
List users
Blogaggregator users
Feed Commands
Add a feed
Blogaggregator addfeed "Hacker News" "https://news.ycombinator.com/rss"

Automatically follows the feed for the current user.

Follow a feed
Blogaggregator follow https://news.ycombinator.com/rss
Unfollow a feed
Blogaggregator unfollow https://news.ycombinator.com/rss
List followed feeds
Blogaggregator following
Posts
Browse posts
Blogaggregator browse

Default limit: 2 posts

Custom limit:

Blogaggregator browse 10
(RSS Fetcher)

Run the background feed collector:

Blogaggregator agg 10s

This will:

Continuously fetch feeds from the database
Parse RSS posts
Store new posts in PostgreSQL
Print newly discovered posts

Stop with Ctrl + C.

Reset Database

For development/testing:

Blogaggregator reset

This deletes all users, feeds, and posts.

Blogaggregator uses:

Go
PostgreSQL
sqlc
goose
RSS (XML)

Notes:
go run . is for development only
more commands:
go run . register alice
go run . login alice
go run . users
go run . reset // deletes all data 
go run . browse
go run . browse 10 // Default limit: 2
go run . addfeed "Hacker News" "https://news.ycombinator.com/rss"
go run . follow https://news.ycombinator.com/rss
go run . unfollow https://news.ycombinator.com/rss
go run . following
Blogaggregator is the production binary
Feed URLs must return valid RSS XML
Duplicate posts are ignored via unique constraints

License

MIT 