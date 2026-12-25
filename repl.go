package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/flasheddy/pokedexcli/internal/pokeapi"
)

// config holds the command registry, PokeAPI client, and pagination URLs,
// enabling shared state for the REPL and its commands.
type config struct {
	commands         map[string]cliCommand
	pokeapiClient    pokeapi.Client
	nextLocationsURL *string
	prevLocationsURL *string
}

// cliCommand defines a single command whose callback receives `*config`
// for shared state.
type cliCommand struct {
	name        string
	description string
	callback    func(*config) error
}

// startRepl runs the REPL loop, looking up and calling commands from cfg.
func startRepl(cfg *config) {
	reader := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		if !reader.Scan() {
			break
		}

		words := cleanInput(reader.Text())
		if len(words) == 0 {
			continue
		}

		commandName := words[0]
		cmd, ok := cfg.commands[commandName]
		if !ok {
			fmt.Println("Unknown command")
			continue
		}
		err := cmd.callback(cfg)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error calling %s: %v\n", cmd.name, err)
		}

	}
	if err := reader.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "error reading input: %v\n", err)
	}
}

// cleanInput lowercases input and splits it into whitespace-separated fields.
func cleanInput(text string) []string {
	return strings.Fields(strings.ToLower(text))
}

// getCommands returns a registry of commands
func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"map": {
			name:        "map",
			description: "Get the next page of locations",
			callback:    commandMapf,
		},
		"mapb": {
			name:        "mapb",
			description: "Get the previous page of locations",
			callback:    commandMapb,
		},
	}
}
