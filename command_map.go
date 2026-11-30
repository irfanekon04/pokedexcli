package main

import "fmt"

func commandMap(cfg *config, args ...string) error {
	url := "https://pokeapi.co/api/v2/location-area/"
	if cfg.nextLocations != nil {
		url = *cfg.nextLocations
	}

	data, err := getLocationAreas(cfg, url)
	if err != nil {
		return err
	}

	for _, location := range data.Results {
		fmt.Println(location.Name)
	}

	cfg.nextLocations = data.Next
	cfg.prevLocations = data.Previous

	return nil
}