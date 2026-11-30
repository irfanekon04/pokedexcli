package main

import "fmt"

func commandMapb(cfg *config, args ...string) error {
	if cfg.prevLocations == nil {
		fmt.Println("you're on the first page")
		return nil
	}

	url := *cfg.prevLocations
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