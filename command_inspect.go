package main

import (
	"errors"
	"fmt"
)

func commandInspect(cfg *config, args []string) error {
	if len(args) < 1 {
		return errors.New("missing id argument (name|int) of the pokemon to inspect")
	}

	pokemon, isExist := cfg.pokedex[args[0]]
	if !isExist {
		fmt.Println("you have not caught that pokemon")
		return nil
	}
	fmt.Printf("%v\n", pokemon)
	return nil
}
