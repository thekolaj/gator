package main

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/lib/pq"
	"github.com/thekolaj/gator/internal/config"
	"github.com/thekolaj/gator/internal/database"
)

type state struct {
	db  *database.Queries
	cfg *config.Config
}

func main() {
	cfg, err := config.Read()
	if err != nil {
		log.Fatalf("error reading config: %v", err)
	}

	db, err := sql.Open("postgres", cfg.DbUrl)
	if err != nil {
		log.Fatalf("error connecting to db: %v", err)
	}
	defer db.Close()
	dbQueries := database.New(db)

	programState := &state{
		db:  dbQueries,
		cfg: &cfg,
	}

	commandsObj := commands{commandMap: make(map[string]func(*state, command) error)}
	commandsObj.register("login", handlerLogin)
	commandsObj.register("register", handlerRegister)
	commandsObj.register("reset", handlerReset)
	commandsObj.register("users", handlerListUsers)
	commandsObj.register("agg", handlerAgg)
	commandsObj.register("addfeed", handlerAddFeed)
	commandsObj.register("feeds", handlerListFeeds)
	commandsObj.register("follow", handlerFollow)
	commandsObj.register("following", handlerListFeedFollows)

	args := os.Args
	if len(args) < 2 {
		log.Fatal("Usage: cli <command> [args...]")
	}

	commandObj := command{Name: args[1], Args: args[2:]}
	err = commandsObj.run(programState, commandObj)
	if err != nil {
		log.Fatalf("error running command: %v", err)
	}
}
