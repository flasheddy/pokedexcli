package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// startRepl supports a simple REPL.
func startRepl() {
	cmdRegistry := getCommands()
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
		cmd, ok := cmdRegistry[commandName]
		if !ok {
			fmt.Println("Unknown command")
			continue
		}
		err := cmd.callback()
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
