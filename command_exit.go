package main

import (
	"fmt"
	"os"
)

// commandExit works as callback for the command exit to close Pokedex.
func commandExit(cfg *config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}
