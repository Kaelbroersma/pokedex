package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/kaelbroersma/pokedex/internal/commands"
	"github.com/kaelbroersma/pokedex/internal/pokeapi"
)

func startREPL(cfg *pokeapi.Config) {
	reader := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		reader.Scan()

		words := cleanInput(reader.Text())
		if len(words) == 0 {
			fmt.Println("Please enter a command")
			return
		}
		command, ok := commands.GetCommands()[words[0]]
		if !ok {
			fmt.Printf("Command \"%v\" not found. Try \"help\"\n", words[0])
		} else{
			var parameter string
			if len(words) > 1 {
				parameter = words[1]
			}
			err := command.Callback(cfg, parameter)
			if err != nil {
				fmt.Println(err)
			}
			continue
		}

	}
}

func cleanInput(text string) []string {
	if text == "" {
		return []string{}
	}
	lowercase := strings.ToLower(text)
	words := strings.Fields(lowercase)

	return words
}
