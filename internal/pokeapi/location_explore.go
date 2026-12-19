package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// ExploreLocations -
func (c *Client) ExploreLocations(location string) (RespDeepLocation, error) {
	url := baseURL + "/location-area/" + location
	locationBytes, isExist := c.cache.Get(url)
	if isExist {
		var locationResp RespDeepLocation

		if err := json.Unmarshal(locationBytes, &locationResp); err == nil {
			return locationResp, nil
		}

	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return RespDeepLocation{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return RespDeepLocation{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return RespDeepLocation{}, fmt.Errorf("unexpected status: %s", resp.Status)
	}

	dat, err := io.ReadAll(resp.Body)
	if err != nil {
		return RespDeepLocation{}, err
	}

	locationsResp := RespDeepLocation{}
	err = json.Unmarshal(dat, &locationsResp)
	if err != nil {
		return RespDeepLocation{}, err
	}

	// cache the bytes after the request and decoding succeed.

	c.cache.Add(url, dat)

	return locationsResp, nil
}
