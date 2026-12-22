package main

type cliCommand struct {
	name        string
	description string
	callback    func() error
}

// getCommands returns a registry of commands to support repl, and command help.
func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
	}
}
