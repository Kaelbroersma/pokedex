package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

func (c *Client) ListLocations(pageURL *string) (RespLocations, error) {
	url := baseURL + "/location-area"
	if pageURL != nil {
		url = *pageURL
	}

	var locationsResp RespLocations

	// Check if cache hit
	if val, ok := c.Cache.Get(url); ok {
		json.Unmarshal(val, &locationsResp)
		return locationsResp, nil
	}
	// If cache not hit, make request.
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return RespLocations{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return RespLocations{}, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return RespLocations{}, err
	}
	// add raw data in bytes to cache
	c.Cache.Add(url, data)

	err = json.Unmarshal(data, &locationsResp)
	if err != nil {
		return RespLocations{}, err
	}

	return locationsResp, nil
}
