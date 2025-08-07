package main

import (
	"time"

	"github.com/kaelbroersma/pokedex/internal/pokeapi"
)

func main() {
	pokeClient := pokeapi.NewClient(5*time.Second, 3*time.Minute)

	initalLocationUrl := "https://pokeapi.co/api/v2/location/"

	cfg := &pokeapi.Config{
		CaughtPokemon:    map[string]pokeapi.PokemonStats{},
		PokeapiClient:    pokeClient,
		NextLocationsURL: &initalLocationUrl,
	}
	startREPL(cfg)
}
