package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/jpball/gator/internal/database"
	"github.com/jpball/gator/internal/rss"
)

type command struct {
	name string
	args []string
}

// Holds all commands the CLI will be able to handle, mapping the command name to its handler function
type commands struct {
	mappings map[string]func(s *state, cmd command) error
}

// Runs a given command with the provided config if it exists
func (c *commands) run(s *state, cmd command) error {
	// Check if the command exists in the mappings
	handler, exists := c.mappings[cmd.name]
	if !exists {
		return fmt.Errorf("unknown command: %s", cmd.name)
	}
	// Run the command handler with the provided state and command
	// Return any errors
	handler_err := handler(s, cmd)
	if handler_err != nil {
		return handler_err
	}
	return nil
}

// Registers a new handler function for a command name
// If the command name is already registered, it overwrites the existing handler
func (c *commands) register(name string, f func(s *state, cmd command) error) {
	if c.mappings == nil {
		c.mappings = make(map[string]func(s *state, cmd command) error)
	}

	c.mappings[name] = f
}

// --
// Calls the GetUsers query to retrieve all users from the database, then prints them to the console
func handlerUsers(s *state, _ command) error {
	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return fmt.Errorf("failed to retrieve users: %v", err)
	}
	current_user_name := s.cfg.CurrentUserName
	// Print each user's name to the console
	// Ensure that the currently logged in user has (current) tag
	for _, user := range users {
		if user.Name == current_user_name {
			fmt.Printf("* %s (current)\n", user.Name)
		} else {
			fmt.Printf("* %s\n", user.Name)
		}
	}
	return nil
}

// --
func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, cmd command) error {
		user, err := s.db.GetUserByName(context.Background(), s.cfg.CurrentUserName)
		if err != nil {
			return err
		}
		return handler(s, cmd, user)
	}
}

// Make sure user is logged in
//_, err := s.db.GetUserByName(context.Background(), s.cfg.CurrentUserName)
//if err != nil {
//	return err
//}
//return handler, nil

// --
func handleAgg(s *state, cmd command) error {
	if len(cmd.args) < 1 {
		return fmt.Errorf("missing 'time_between_reqs' argument")
	}

	time_between_reqs, err := time.ParseDuration(cmd.args[0])
	if err != nil {
		return fmt.Errorf("error when parsing time: %v", err)
	}

	fmt.Printf("Collecting feeds every %s\n", time_between_reqs)
	ticker := time.NewTicker(time_between_reqs)
	for ; ; <-ticker.C {
		scrapeFeeds(s)
	}
	return nil
}

// --
// Creates a new user in the database
func handlerRegister(s *state, cmd command) error {
	// Ensure a name was passed into the command args
	if len(cmd.args) < 1 {
		return fmt.Errorf("register command requires a name argument")
	}

	name := cmd.args[0]
	if name == "" {
		return fmt.Errorf("name argument cannot be empty")
	}

	// Check if a user with the same name already exists
	if _, err := s.db.GetUserByName(context.Background(), name); err == nil {
		fmt.Println(fmt.Errorf("a user with the name %s already exists", cmd.args[0]))
		os.Exit(1)
	}

	params := database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      name,
	}
	// Create the user in the DB via the CreateUser query
	user, err := s.db.CreateUser(context.Background(), params)
	if err != nil {
		return fmt.Errorf("failed to create user: %v", err)
	}
	// Set the current user in the config to the newly created user and save it to the .gatorconfig.json file
	err = s.cfg.SetUser(user.Name, user.ID)
	if err != nil {
		return fmt.Errorf("failed to set user in config: %v", err)
	}
	// Print registration success message and log user's data to the console
	fmt.Printf("Registration successful! Current user set to %s\n", user.Name)
	//fmt.Printf("User data: ID=%s, CreatedAt=%s, UpdatedAt=%s, Name=%s\n", user.ID, user.CreatedAt, user.UpdatedAt, user.Name)
	return nil
}

// Logs the user in by setting the current user name in the config and saving it to the .gatorconfig.json file
func handlerLogin(s *state, cmd command) error {
	// Login command requires a single username argument
	if len(cmd.args) != 1 {
		return fmt.Errorf("missing 'username' argument")
	}

	username := cmd.args[0]

	// Check if the user exists in the database
	usr_acc, err := s.db.GetUserByName(context.Background(), username)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("no user found with username '%s'", username)
	} else if err != nil {
		return fmt.Errorf("failed to find user: %v", err)
	}

	err = s.cfg.SetUser(username, usr_acc.ID) // Set the user in the config and save it to the file
	if err != nil {
		return fmt.Errorf("failed to set user: %v", err)
	}
	fmt.Printf("login complete: username set to %s\n", username)
	return nil
}

// --
// Runs the ResetUsers query which wipes all records from the users table in the database, then prints a success message to the console
func handlerReset(s *state, _ command) error {
	err := s.db.ResetUsers(context.Background())
	if err != nil {
		return fmt.Errorf("failed to set user: %v", err)
	}
	fmt.Println("Users table reset successfully!")
	return nil
}

// --
// Creates a new command struct with the provided name and arguments
func NewCommand(name string, args []string) command {
	return command{name: name, args: args}
}

// --
// addfeed takes 2 args:
//
//	name: The name of the URL
//	url: The url of the feed
//
// Add this feed to the feeds db table
func handlerAddFeed(s *state, cmd command, user database.User) error {

	// Ensure there are 2 arguments
	if len(cmd.args) < 2 {
		return fmt.Errorf("missing 'url' argument")
	}

	name := cmd.args[0]
	url := cmd.args[1]

	// See if this feed already exists
	feed, err := s.db.GetFeedByURL(context.Background(), url)
	if !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("feed already added")
	}

	params := database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      name,
		Url:       url,
		UserID:    s.cfg.CurrentUserID,
	}
	feed, err = s.db.CreateFeed(context.Background(), params)
	if err != nil {
		return fmt.Errorf("failed to create feed: %v", err)
	}

	// Make user follow the feed
	// Make a feed follow record for the current user
	err = makeFeedFollowRecord(s.cfg.CurrentUserID, feed.ID, s)
	if err != nil {
		return fmt.Errorf("could not create feed follow: %v", err)
	}

	fmt.Printf("Feed: %s was successfully added\n", feed.Name)
	return nil
}

// --
// Prints all feeds in the db to the console
func handlerFeeds(s *state, _ command) error {
	// Get the feeds
	feeds, err := s.db.GetAllFeeds(context.Background())
	if err != nil {
		return fmt.Errorf("failed to get feeds: %v", err)
	}

	if len(feeds) == 0 {
		fmt.Printf("No feeds found.\n")
		return nil
	}

	// Print out the feeds to the console
	for _, feed := range feeds {
		fmt.Printf("%s [[%s]]\n", feed.Name, feed.Url)
		fmt.Printf("-- added by %s\n", feed.AuthorName)
	}
	return nil
}

// --
// Takes a single 'url' argument and creates a new feed follow record for the user.
func handlerFollow(s *state, cmd command, user database.User) error {
	// Ensure there's a url argmuent provided
	if len(cmd.args) < 1 {
		return fmt.Errorf("missing 'url' to follow")
	}

	url := cmd.args[0]
	// Get the record from the db if already present
	feed, err := s.db.GetFeedByURL(context.Background(), url)
	if errors.Is(err, sql.ErrNoRows) {
		// Feed not found in db
		return fmt.Errorf("feed not found")
	} else if err != nil {
		return fmt.Errorf("failed to follow feed by url: %v", err)
	}

	// Make a feed follow record for the current user
	err = makeFeedFollowRecord(s.cfg.CurrentUserID, feed.ID, s)
	if err != nil {
		return fmt.Errorf("could not create feed follow: %v", err)
	}
	// Print out feed follow info
	fmt.Printf("User '%s' just followed '%s' @ [%s]\n", s.cfg.CurrentUserName, feed.Name, url)
	return nil
}

// --
// Prints the names of the feeds the current user is following
func handlerFollowing(s *state, _ command, user database.User) error {
	curr_user_id := s.cfg.CurrentUserID
	// Get the FeedFollows
	feed_follows, err := s.db.GetFeedFollowsFromUser(context.Background(), curr_user_id)
	if err != nil {
		return fmt.Errorf("failed to get followed feeds: %v", err)
	}

	if len(feed_follows) == 0 {
		fmt.Printf("User %s is has no followed feeds\n", s.cfg.CurrentUserName)
		return nil
	}

	fmt.Printf("User %s is following:\n", s.cfg.CurrentUserName)
	// Print out the names of the current user
	for _, feed := range feed_follows {
		fmt.Printf("  %s\n", feed.Feedname)
	}
	return nil
}

// --
// Helper function that creates a feed follow record for a given user and feed
func makeFeedFollowRecord(user_id uuid.UUID, feed_id uuid.UUID, s *state) error {

	// Check for existing follow
	_, err := s.db.GetFeedFollowMatch(context.Background(), database.GetFeedFollowMatchParams{UserID: user_id, FeedID: feed_id})
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("error when checking for matching feed follow: %v", err)
	}

	fmt.Printf("Attempting to match user [%s] to feed [%s]\n", user_id, feed_id)
	// No previous matching feed follow record found
	// User may continue creating a feed follow record
	params := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user_id,
		FeedID:    feed_id,
	}
	_, err = s.db.CreateFeedFollow(context.Background(), params)
	if err != nil {
		return fmt.Errorf("failed to create feed follow: %v", err)
	}
	return nil
}

// --
// Unfollows the feed for the user
func handlerUnfollow(s *state, cmd command, user database.User) error {
	// Requires a 'url' argument
	if len(cmd.args) < 1 {
		return fmt.Errorf("missing 'url' argument")
	}

	// Find the feed from the given url
	url := cmd.args[0]
	feed, err := s.db.GetFeedByURL(context.Background(), url)
	if errors.Is(err, sql.ErrNoRows) {
		// Feed with that URL is not found
		return fmt.Errorf("could not find feed with url: %s", url)
	} else if err != nil {
		return fmt.Errorf("error searching for feed: %v", err)
	}

	err = s.db.DeleteFeedFollow(context.Background(), database.DeleteFeedFollowParams{FeedID: feed.ID, UserID: user.ID})
	if err != nil {
		return fmt.Errorf("error when trying to unfollow: %v", err)
	}
	return nil
}

// --
func handlerBrowse(s *state, cmd command, user database.User) error {
	// 'limit' arg is optional, defaults to 2
	limit := 2
	if len(cmd.args) >= 1 {
		// Ensure cmd.args[0] is a number
		n, err := strconv.Atoi(cmd.args[0])
		if err != nil {
			fmt.Printf("specified limit invalid, defaulting limit to 2")
			limit = 2
		} else {
			limit = n
		}
	}
	params := database.GetPostsForUserParams{
		Limit:  int32(limit),
		UserID: user.ID,
	}

	// Get the newest posts
	new_posts, err := s.db.GetPostsForUser(context.Background(), params)
	if err != nil {
		return fmt.Errorf("unable to get posts: %v", err)
	}

	// Print out the posts
	for _, post := range new_posts {
		fmt.Printf("%s\n%s\n", post.Title, post.Description)
	}

	return nil
}

// --
// Fetches oldest feed that needs to be updated
func scrapeFeeds(s *state) error {
	// Get next feed from db
	next_feed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return fmt.Errorf("unable to find next feed to fetch: %v", err)
	}
	// Fetch feed
	new_feed, err := rss.FetchFeed(context.Background(), next_feed.Url)
	if err != nil {
		return fmt.Errorf("unable to fetch feed: %v", err)
	}
	// Mark the feed as fetches
	err = s.db.MarkFeedFetched(context.Background(), next_feed.ID)
	if err != nil {
		return fmt.Errorf("unable to mark feed as fetched: %v", err)
	}

	// Print the feed items to the console
	for _, post := range new_feed.Channel.Item {
		pub_time, err := time.Parse(time.Layout, post.PubDate)
		if err != nil {
			fmt.Printf("error: failed to parse time: %v", err)
		}
		params := database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			Title:       post.Title,
			Url:         post.Link,
			Description: post.Description,
			PublishedAt: pub_time,
			FeedID:      next_feed.ID,
		}

		// Save the post to the db
		new_post, err := s.db.CreatePost(context.Background(), params)
		if err != nil {
			fmt.Printf("error: failed to create post: %v", err)
		}
		fmt.Printf("%s\n", new_post.Title)

	}
	return nil
}
