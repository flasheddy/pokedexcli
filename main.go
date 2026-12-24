package main

// main builds cli command config and start REPL
func main() {
	cfg := &config{
		commands: getCommands(),
		nextUrl:  "https://pokeapi.co/api/v2/location-area/?limit=20",
	}

	startRepl(cfg)
}
