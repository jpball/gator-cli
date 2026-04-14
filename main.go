package main

import (
	"database/sql"
	"fmt"
	"os"

	"github.com/jpball/gator/internal/config"
	"github.com/jpball/gator/internal/database"
	_ "github.com/lib/pq"
)

type state struct {
	cfg *config.Config
	db  *database.Queries
}

const DEBUG = false

func main() {
	// Initial file read
	cfg, err := config.Read()
	if err != nil {
		fmt.Println("Error reading config:", err)
		os.Exit(1)
	}
	// State will hold the current configuration data
	db, err := sql.Open("postgres", cfg.DbURL)
	if err != nil {
		fmt.Println("Error opening database:", err)
		os.Exit(1)
	}
	state := state{cfg: &cfg, db: database.New(db)}

	// Commands will hold all commands the CLI can handle
	commands := InitializeCommands()

	// Syntax: gator <command> [args...]
	if len(os.Args) < 2 { // Less than 2 args means no command was provided
		fmt.Println("Usage: gator <command> [args...]")
		os.Exit(1)
	}

	// We can ignore the first argument since it's the command name, the rest are command arguments
	//  The first argument is the command name, the rest are command arguments
	cli_args := os.Args[1:]
	if DEBUG {
		fmt.Printf("CFG: %s\n", cfg.ToString())
		fmt.Print("ARGS: \n")
		for i, arg := range cli_args {
			fmt.Printf(" %d: %s\n", i, arg)
		}
	}

	// Extract the command name and arguments
	command_name := cli_args[0]
	command_args := cli_args[1:]
	// Run the command with the current state
	err = commands.run(&state, NewCommand(command_name, command_args))
	if err != nil {
		fmt.Printf("Error running command: %v\n", err)
		os.Exit(1)
	}

}

// --
func InitializeCommands() commands {
	commands := commands{}
	commands.register("login", handlerLogin)
	commands.register("register", handlerRegister)
	commands.register("reset", handlerReset)
	commands.register("users", handlerUsers)
	commands.register("agg", handleAgg)
	commands.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	commands.register("feeds", handlerFeeds)
	commands.register("follow", middlewareLoggedIn(handlerFollow))
	commands.register("following", middlewareLoggedIn(handlerFollowing))
	commands.register("unfollow", middlewareLoggedIn(handlerUnfollow))

	return commands
}
