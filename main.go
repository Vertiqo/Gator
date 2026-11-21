package main

import (
	"log"
	"os"

	"github.com/vertiqo/gator/internal/config"
)

type state struct {
	cfg *config.Config
}

func main() {

	cfg, err := config.Read()

	if err != nil {
		log.Fatalf("couldnt load config: %v", err)
	}
	appState := state{cfg: &cfg}

	cmds := commands{cmds: make(map[string]func(*state, command) error)}

	cmds.register("login", handlerLogin)

	if len(os.Args) < 2 {
		log.Fatal("no command provided")
	}
	cmd := command{name: os.Args[1], args: os.Args[2:]}

	err = cmds.run(&appState, cmd)
	if err != nil {
		log.Fatal(err)
	}
}
