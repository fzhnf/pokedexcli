package main

import (
	"fmt"
)

func commandPokedex(cfg *config, _ []string) error {
	fmt.Printf("%v\n", cfg.pokedex)
	return nil
}
