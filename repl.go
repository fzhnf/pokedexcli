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
	callback    func() error
}

func getCliCommands() map[string]cliCommand {
	return map[string]cliCommand{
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
	}
}

func cleanInput(text string) []string {
	return strings.Fields(strings.ToLower(text))
}

func startRepl() {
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
			cliCommand, ok := getCliCommands()[userInput[0]]
			if !ok {
				fmt.Println("Unknown command")
				continue
			}

			err := cliCommand.callback()
			if err != nil {
				fmt.Println(err)
			}

		}

	}
}
