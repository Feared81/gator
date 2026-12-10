package main

import (
	"database/sql"
	"log"
	"os"

	"github.com/Feared81/gator/internal/config"
	"github.com/Feared81/gator/internal/database"
	_ "github.com/lib/pq"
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

	db, err := sql.Open("postgres", cfg.DBURL)
	if err != nil {
		log.Fatalf("error opening database: %v", err)
	}
	defer db.Close()

	dbQueries := database.New(db)

	s := &state{
		db:  dbQueries,
		cfg: &cfg,
	}

	cmd := commands{
		registeredCommands: make(map[string]func(*state, command) error),
	}
	cmd.register("login", handlerLogin)
	cmd.register("register", handlerRegister)
	cmd.register("reset", handlerReset)
	cmd.register("users", handlerUsers)
	cmd.register("agg", handlerAgg)
	cmd.register("addfeed", handlerAddFeed)
	cmd.register("feeds", handlerFeeds)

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
