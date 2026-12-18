package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type locationAreaResponse struct {
	Count   int     `json:"count"`
	Next    *string `json:"next"`
	Prev    *string `json:"previous"`
	Results []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

func commandMap(cfg *config) error {
	resp, err := http.Get("https://pokeapi.co/api/v2/location-area/")
	if err != nil {
		return err
	}

	defer resp.Body.Close()

	var locationArea locationAreaResponse
	if err := json.NewDecoder(resp.Body).Decode(&locationArea); err != nil {
		return err
	}
	cfg.MapNextURL = locationArea.Next
	cfg.MapPrevURL = locationArea.Prev
	for _, location := range locationArea.Results {
		fmt.Println(location.Name)
	}

	return nil
}
