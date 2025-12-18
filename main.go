package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/dylst/gator/internal/cli"
	"github.com/dylst/gator/internal/config"
	"github.com/dylst/gator/internal/database"
	_ "github.com/lib/pq"
)


func main() {
	cfg, err := config.Read()
	if err != nil {
		log.Fatalf("error reading config: %v", err)
	}

	db, err := sql.Open("postgres", cfg.DbURL)
	if err != nil {
		log.Fatalf("error opening database: %v", err)
	}
	defer db.Close()

	dbQueries := database.New(db)

	state := cli.State{
		Db: dbQueries,
		Config: &cfg,
	}

	commands := cli.Commands{
		Cmds: make(map[string]func(s *cli.State, cmd cli.Command)error),
	}
	commands.Register("login", cli.HandlerLogin)
	commands.Register("register", cli.HandlerRegister)
	commands.Register("reset", cli.HandlerReset)
	commands.Register("users", cli.HandlerGetUsers)
	commands.Register("agg", cli.HandlerFetchFeed)
	commands.Register("addfeed", cli.MiddlewareLoggedIn(cli.HandlerAddFeed))
	commands.Register("feeds", cli.HandlerListFeeds)
	commands.Register("follow", cli.MiddlewareLoggedIn(cli.HandlerFollow))
	commands.Register("following", cli.MiddlewareLoggedIn(cli.HandlerFollowing))
	commands.Register("unfollow", cli.MiddlewareLoggedIn(cli.HandlerUnfollow))
	commands.Register("browse", cli.MiddlewareLoggedIn(cli.HandlerBrowse))
	args := os.Args
	if len(args) < 2 {
		fmt.Println("not enough arguments were provided")
		os.Exit(1)
	}

	name := args[1]
	cmd_args := args[2:]

	err = commands.Run(&state, cli.Command{Name: name, Arguments: cmd_args,})
	if err != nil {
		fmt.Printf("error running command: %v\n", err)
		os.Exit(1)
	}
	
}