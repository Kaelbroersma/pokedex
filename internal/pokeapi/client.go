package pokeapi

import (
	"net/http"
	"time"

	"github.com/kaelbroersma/pokedex/internal/pokecache"
)

type Config struct {
	PokeapiClient    *Client
	NextLocationsURL *string
	PrevLocationsURL *string
	CaughtPokemon    map[string]PokemonStats
}

type Client struct {
	Cache      pokecache.Cache
	httpClient http.Client
}

func NewClient(timeout, cacheInterval time.Duration) *Client {
	return &Client{
		Cache: *pokecache.NewCache(cacheInterval),
		httpClient: http.Client{
			Timeout: timeout,
		},
	}
}
