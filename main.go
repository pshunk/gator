package main

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/lib/pq"
	"github.com/pshunk/gator/internal/config"
	"github.com/pshunk/gator/internal/database"
)

func main() {
	c, err := config.Read()
	if err != nil {
		log.Fatal(err)
	}
	dbURL := c.DbURL
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal(err)
	}
	s := state{
		config: &c,
		db:     database.New(db),
	}
	commands := commands{
		commandMap: map[string]func(*state, command) error{},
	}
	commands.register("login", handlerLogin)
	commands.register("register", handlerRegister)
	commands.register("reset", handlerReset)
	commands.register("users", handlerUsers)
	commands.register("agg", handlerAgg)
	commands.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	commands.register("feeds", handlerFeeds)
	commands.register("follow", middlewareLoggedIn(handlerFollow))
	commands.register("following", middlewareLoggedIn(handlerFollowing))
	commands.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	commands.register("browse", middlewareLoggedIn(handlerBrowse))
	args := os.Args
	if len(args) < 2 {
		log.Fatal("Error: not enough arguments")
	}
	cmd := command{
		name:      args[1],
		arguments: args[2:],
	}
	err = commands.run(&s, cmd)
	if err != nil {
		log.Fatal(err)
	}
}

type state struct {
	config *config.Config
	db     *database.Queries
}
