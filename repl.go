package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*config) error
}

type config struct {
	MapNextURL *string
	MapPrevURL *string
	Commands   map[string]cliCommand
}

func cleanInput(text string) []string {
	return strings.Fields(strings.ToLower(text))
}

func startRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				fmt.Printf("scanner error: %v", err)
			}
		} else {
			userInput := cleanInput(scanner.Text())
			if len(userInput) == 0 {
				continue
			}
			cliCommand, ok := cfg.Commands[userInput[0]]
			if !ok {
				fmt.Println("Unknown command")
				continue
			}

			err := cliCommand.callback(cfg)
			if err != nil {
				fmt.Println(err)
			}

		}

	}
}
