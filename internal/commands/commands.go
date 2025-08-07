package commands

import "github.com/kaelbroersma/pokedex/internal/pokeapi"

type cliCommand struct {
	Name        string
	Description string
	Callback    func(*pokeapi.Config, string) error
}

func GetCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"help": {
			Name:        "help",
			Description: "displays a help message",
			Callback:    commandHelp,
		},

		"exit": {
			Name:        "exit",
			Description: "exit the pokedex CLI",
			Callback:    commandExit,
		},

		"map": {
			Name:        "map",
			Description: "Retrieve the next page of locations",
			Callback:    commandMapf,
		},

		"mapb": {
			Name:        "map-back",
			Description: "Retrieve the previous page of locations",
			Callback:    commandMapb,
		},
		"explore": {
			Name:        "explore",
			Description: "Retrieve a list of pokemon available in a specific location",
			Callback:    commandExplore,
		},
		"catch": {
			Name:        "catch",
			Description: "catch a pokemon",
			Callback:    commandCatch,
		},
		"inspect": {
			Name:        "inspect",
			Description: "Inspect your caught pokemon (usage: inspect <caught pokemon>)",
			Callback:    commandInspect,
		},
		"pokedex": {
			Name:        "pokedex",
			Description: "View all caught pokemon",
			Callback:    commandPokedex,
		},
	}
}
