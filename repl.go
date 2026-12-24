package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// config holds the command registry,
// enables shared state for the REPL and its commands.
type config struct {
	commands map[string]cliCommand
	nextUrl  string
	lastUrl  string
}

// cliCommand defines a command registry,
// cliCommand.callback takes `*config` to enable state shared.
type cliCommand struct {
	name        string
	description string
	callback    func(*config) error
}

// startRepl takes cfg of `*config`, supports command loopkup in the REPL.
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

// cleanInput parses input and returns slice of strings for repl usage, such as command definitions.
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
			description: "Displays the names of 20 location areas in the Pokemon world",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays back the names of 20 location areas",
			callback:    commandMapb,
		},
	}
}
