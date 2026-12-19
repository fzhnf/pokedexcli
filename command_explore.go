package main

import (
	"errors"
	"fmt"
)

func commandExplore(cfg *config, args []string) error {
	if len(args) < 1 {
		// args[0] exists
		return errors.New("missing id argument (name|int) of the location area to explore")
	}
	fmt.Printf("Exploring %s... \n", args[0])

	locationsResp, err := cfg.pokeapiClient.ExploreLocations(args[0])
	if err != nil {
		return err
	}

	for _, pokemon := range locationsResp.PokemonEncounters {
		fmt.Println(pokemon.Pokemon.Name)
	}
	return nil
}
