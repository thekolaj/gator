package main

import (
	"log"
	"os"

	"github.com/thekolaj/gator/internal/config"
)

func main() {
	cfg, err := config.Read()
	if err != nil {
		log.Fatalf("error reading config: %v", err)
	}

	statePtr := &state{cfg: &cfg}
	commandsObj := commands{commandMap: make(map[string]func(*state, command) error)}
	commandsObj.register("login", handlerLogin)

	args := os.Args
	if len(args) < 2 {
		log.Fatalf("no command given")
	}

	commandObj := command{Name: args[1], Args: args[2:]}
	err = commandsObj.run(statePtr, commandObj)
	if err != nil {
		log.Fatalf("error running command: %v", err)
	}
}

type state struct {
	cfg *config.Config
}
