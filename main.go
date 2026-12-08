package main

import (
	"log"
	"os"

	"github.com/Feared81/gator/internal/config"
)

type state struct {
	cfg *config.Config
}

func main() {
	cfg, err := config.Read()
	if err != nil {
		log.Fatalf("error reading config: %v", err)
	}

	s := &state{
		cfg: &cfg,
	}

	cmd := commands{
		registeredCommands: make(map[string]func(*state, command) error),
	}
	cmd.register("login", handlerLogin)

	if len(os.Args) < 2 {
		log.Fatal("Usage: cli <commands> [args...]")
	}

	cmdInput := command{
		name: os.Args[1],
		args: os.Args[2:],
	}

	if err := cmd.run(s, cmdInput); err != nil {
		log.Fatal(err)
	}
}
