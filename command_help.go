package main

import "fmt"

func commandHelp(cfg *config) error {
	fmt.Print("\nWelcome to the Pokedex!\nUsage:\n")
	for _, property := range cfg.Commands {
		fmt.Printf("%s: %s\n", property.name, property.description)
	}
	fmt.Println()
	return nil
}
