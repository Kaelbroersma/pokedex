package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// append location to pokemonURL
func (c *Client) ListPokemon(location *string) (LocationData, error) {
	if location == nil {
		fmt.Println("Invalid location. Try commmand locations for details")
		return LocationData{}, fmt.Errorf("invalid location in call listpokemon")
	}
	getURL := "https://pokeapi.co/api/v2/location-area/" + *location + "-area"

	fmt.Println("-------------------")
	fmt.Printf("Exploring %v:\n", *location)
	fmt.Println("Found pokemon:")
	fmt.Println("-------------------")

	var RespPokemon LocationData
	// IF found in cache :
	if val, ok := c.Cache.Get(getURL); ok {
		json.Unmarshal(val, &RespPokemon)
		return RespPokemon, nil
	}
	// IF not found in cache : make request
	req, err := http.NewRequest("GET", getURL, nil)
	if err != nil {
		return LocationData{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return LocationData{}, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return LocationData{}, err
	}
	// add raw bytes to cache
	c.Cache.Add(getURL, data)

	err = json.Unmarshal(data, &RespPokemon)
	if err != nil {
		return LocationData{}, err
	}

	return RespPokemon, nil
}
