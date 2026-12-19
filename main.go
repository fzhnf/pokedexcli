package main

import (
	"time"

	"tangled.org/tima-gutmensch.fzhnf.my.id/pokedexcli/internal/pokeapi"
)

func main() {
	pokeClient := pokeapi.NewClient(5*time.Second, time.Minute*5)
	cfg := &config{
		commands:      getCommands(),
		pokedex:       make(map[string]pokeapi.Pokemon),
		pokeapiClient: pokeClient,
	}

	startRepl(cfg)
}
