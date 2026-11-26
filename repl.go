package main

import (
	"strings"
	"bufio"
	"os"
	"fmt"
)

type cliCommand struct {
	name string
	description string
	callback func(*config) error
}

type config struct {
	commands map[string]cliCommand

}

func cleanInput(text string) []string {
	words := strings.Fields(strings.ToLower(text))
	return words

}


func startRepl(cfg *config) {

	scanner := bufio.NewScanner(os.Stdin)

	

	for {
		fmt.Print("Pokedex > ")

		if !scanner.Scan() {
			break
		}

		input := scanner.Text()
		words := cleanInput(input)

		if len(words) == 0 {
			continue
		}

		commandName := words[0]

		command, exists := cfg.commands[commandName]

		if !exists {
			fmt.Println("Unknown command")
			continue
		}

		err := command.callback(cfg)

		if err != nil {
			fmt.Println(err)
		}
	}
}

	