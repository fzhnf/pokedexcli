package main

import (
	"errors"
	"fmt"
	"math/rand"
)

func commandCatch(cfg *config, args []string) error {
	if len(args) < 1 {
		return errors.New("missing id argument (name|int) of the pokemon to catch")
	}

	fmt.Printf("Throwing a Pokeball at %s... \n", args[0])

	pokemon, err := cfg.pokeapiClient.CatchPokemon(args[0])
	if err != nil {
		return err
	}

	// use the pokemon's "base experience" to determine the chance of
	// catching it. The higher the base experience, the harder it should be
	// to catch
	if rand.Intn(pokemon.BaseExperience) > 40 {
		fmt.Printf("%s escaped!\n", pokemon.Name)
		return nil
	}
	cfg.pokedex[pokemon.Name] = pokemon

	fmt.Printf("%s was caught!\n", pokemon.Name)

	return nil
}
