# Gator

> Built as part of the [Boot.dev](https://www.boot.dev) "Back-end Developer" course pathway.

Gator is a command-line RSS feed aggregator. It lets you subscribe to RSS feeds (blogs, news sites, podcasts, etc.), automatically fetch new posts in the background, and browse them — all from your terminal.

## What it does

- **Subscribe to RSS feeds** from any website that publishes one
- **Automatically pull new posts** on a schedule you control
- **Browse the latest posts** from feeds you follow
- **Support multiple users** on the same machine, each with their own subscriptions

## Requirements

- Go 1.25 or newer
- A PostgreSQL database

## Setup

### 1. Configure the database

Gator needs a PostgreSQL database to store users, feeds, and posts. Create a database and note its connection URL (it looks like `postgres://user:password@localhost:5432/dbname`).

### 2. Create the config file

Create a file called `.gatorconfig.json` in your home directory with the following contents:

```json
{
  "db_url": "postgres://user:password@localhost:5432/your_db_name"
}
```

Replace the `db_url` value with your actual database connection string.

### 3. Install Gator

```bash
go install github.com/jpball/gator@latest
```

Or clone and build from source:

```bash
git clone https://github.com/jpball/gator
cd gator
go build -o gator .
```

## Usage

All commands follow this pattern:

```
gator <command> [arguments]
```

### User management

| Command | What it does |
|---|---|
| `gator register <name>` | Create a new user account and log in as them |
| `gator login <name>` | Switch to an existing user account |
| `gator users` | List all users (the current user is marked) |
| `gator reset` | Delete all users and their data |

### Managing feeds

| Command | What it does |
|---|---|
| `gator addfeed <name> <url>` | Add a new RSS feed and automatically follow it |
| `gator feeds` | List all feeds in the system |
| `gator follow <url>` | Follow an existing feed |
| `gator following` | List feeds you're currently following |
| `gator unfollow <url>` | Unfollow a feed |

### Fetching and reading posts

| Command | What it does |
|---|---|
| `gator agg <interval>` | Start the aggregator — continuously fetch new posts at the given interval |
| `gator browse [limit]` | Show the latest posts from your followed feeds (default: 2) |

The interval for `agg` uses Go duration format: `30s` for 30 seconds, `5m` for 5 minutes, `1h` for 1 hour.

## Example workflow

```bash
# Create an account
gator register alice

# Add some feeds to follow
gator addfeed "Hacker News" https://news.ycombinator.com/rss
gator addfeed "Go Blog" https://go.dev/blog/feed.atom

# Start fetching posts every 5 minutes (keep this running in a terminal)
gator agg 5m

# In another terminal, browse the latest posts
gator browse 10
```
