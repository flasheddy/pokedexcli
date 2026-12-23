package main

// main builds cli command config and start REPL
func main() {
	cfg := &config{
		commands: getCommands(),
	}

	startRepl(cfg)
}
