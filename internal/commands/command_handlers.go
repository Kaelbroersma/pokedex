package commands

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/kaelbroersma/pokedex/internal/pokeapi"
)

func commandHelp(cfg *pokeapi.Config, param1 string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()
	for _, cmd := range GetCommands() {
		fmt.Printf("%s: %s\n", cmd.Name, cmd.Description)
	}
	fmt.Println()
	return nil
}

func commandExit(cfg *pokeapi.Config, param1 string) error {
	fmt.Println("Exiting the PokeDex CLI. Thank you for using! :)")
	os.Exit(0)
	return nil
}

func commandMapb(cfg *pokeapi.Config, param1 string) error {
	if cfg.PrevLocationsURL == nil {
		return errors.New("you're on the first page")
	}

	apiResp, err := cfg.PokeapiClient.ListLocations(cfg.PrevLocationsURL)
	if err != nil {
		return err
	}

	cfg.NextLocationsURL = apiResp.Next
	cfg.PrevLocationsURL = apiResp.Previous

	// Loop and Print
	for _, loc := range apiResp.Results {
		fmt.Println(loc.Name)
	}
	return nil
}

func commandMapf(cfg *pokeapi.Config, param1 string) error {
	apiResp, err := cfg.PokeapiClient.ListLocations(cfg.NextLocationsURL)
	if err != nil {
		return err
	}

	cfg.NextLocationsURL = apiResp.Next
	cfg.PrevLocationsURL = apiResp.Previous

	for _, loc := range apiResp.Results {
		fmt.Println(loc.Name)
	}

	return nil
}

func commandExplore(cfg *pokeapi.Config, param1 string) error {
	var RespPokemon pokeapi.LocationData

	resp, err := cfg.PokeapiClient.ListPokemon(&param1)
	if err != nil {
		return errors.New("error occured when fetching list of pokemon from location")
	}
	RespPokemon = resp

	for _, result := range RespPokemon.PokemonEncounters {
		fmt.Println(result.Pokemon.Name)
	}
	fmt.Println("-------------------")
	return nil
}

func commandCatch(cfg *pokeapi.Config, param1 string) error {
	fmt.Printf("\nThrowing a Pokeball at %v...\n\n", param1)
	statistics, err := cfg.PokeapiClient.GetPokemonStats(param1)
	if err != nil {
		fmt.Println("is this a valid pokemon?")
		return err
	}

	didCatch := pokeapi.DoesCatch(statistics.BaseExperience)
	if !didCatch {
		return fmt.Errorf("did not catch! sorry")
	}
	fmt.Printf("\nyou just caught a wild %v!\n\n", param1)
	pokemon := statistics
	cfg.CaughtPokemon[pokemon.Name] = pokemon
	return nil
}

func commandInspect(cfg *pokeapi.Config, param1 string) error {
	var pokemonStats pokeapi.PokemonStats
	pokemon := "https://pokeapi.co/api/v2/pokemon/" + param1

	val, ok := cfg.PokeapiClient.Cache.Get(pokemon)
	if !ok {
		return fmt.Errorf("you have not caught this pokemon yet.")
	}

	err := json.Unmarshal(val, &pokemonStats)
	if err != nil {
		return err
	}

	fmt.Printf("\nName: %v\n", pokemonStats.Name)
	fmt.Printf("Height: %v\n", pokemonStats.Height)
	fmt.Printf("Weight: %v\n", pokemonStats.Weight)
	fmt.Println("Stats:")
	for _, stat := range pokemonStats.Stats {
		fmt.Printf("   -%s: %v\n", stat.Stat.Name, stat.BaseStat)
	}
	fmt.Println("Types:")
	for _, typeInfo := range pokemonStats.Types {
		fmt.Println("   -", typeInfo.Type.Name)
	}

	return nil
}

func commandPokedex(cfg *pokeapi.Config, param1 string) error {
	fmt.Println("Your Pokedex:")
	for _, pokemon := range cfg.CaughtPokemon {
		fmt.Println("   - ", pokemon.Name)
	}
	return nil
}
