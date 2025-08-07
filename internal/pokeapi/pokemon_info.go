package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

func (c *Client) GetPokemonStats(params1 string) (PokemonStats, error) {
	url := "https://pokeapi.co/api/v2/pokemon/" + params1

	var statistics PokemonStats

	// Check if result is in Cache
	val, ok := c.Cache.Get(url)
	if ok {
		err := json.Unmarshal(val, &statistics)
		if err != nil {
			return PokemonStats{}, err
		}
		return statistics, nil
	}

	// Initialize our request to URL
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return PokemonStats{}, err
	}

	// Make request

	res, err := c.httpClient.Do(req)
	if err != nil {
		return PokemonStats{}, err
	}
	defer res.Body.Close()

	// Read and decode request
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return PokemonStats{}, err
	}

	err = json.Unmarshal(body, &statistics)
	if err != nil {
		return PokemonStats{}, err
	}

	c.Cache.Add(url, body)

	return statistics, nil
}
