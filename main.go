package main

import (
	"time"

	"github.com/flasheddy/pokedexcli/internal/pokeapi"
)

// main creates the PokeAPI client and CLI config, then starts the REPL.
func main() {
	pokeClient := pokeapi.NewClient(5 * time.Second)
	cfg := &config{
		commands:      getCommands(),
		pokeapiClient: pokeClient,
	}

	startRepl(cfg)
}
