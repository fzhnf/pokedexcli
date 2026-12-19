package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// CatchPokemon -
func (c *Client) CatchPokemon(pokemon string) (Pokemon, error) {
	url := baseURL + "/pokemon/" + pokemon
	pokemonBytes, isExist := c.cache.Get(url)
	if isExist {
		var locationResp Pokemon

		if err := json.Unmarshal(pokemonBytes, &locationResp); err == nil {
			return locationResp, nil
		}

	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return Pokemon{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return Pokemon{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return Pokemon{}, fmt.Errorf("unexpected status: %s", resp.Status)
	}

	dat, err := io.ReadAll(resp.Body)
	if err != nil {
		return Pokemon{}, err
	}

	locationsResp := Pokemon{}
	err = json.Unmarshal(dat, &locationsResp)
	if err != nil {
		return Pokemon{}, err
	}

	// cache the bytes after the request and decoding succeed.

	c.cache.Add(url, dat)

	return locationsResp, nil
}
