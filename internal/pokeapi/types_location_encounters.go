package pokeapi

type LocationData struct {
	PokemonEncounters []LocationEncounter `json:"pokemon_encounters"`
}

type LocationEncounter struct {
	Pokemon LocationPokemonInfo `json:"pokemon"`
}

type LocationPokemonInfo struct {
	Name string `json:"name"`
	URL  string `json:"URL"`
}
