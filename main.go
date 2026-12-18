package main

func main() {
	cfg := config{
		Commands: map[string]cliCommand{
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
			"map": {
				name:        "map",
				description: "display location areas in the pokemon worlds",
				callback:    commandMap,
			},
		},
	}
	startRepl(&cfg)
}
