package main

import (
	"net/http"
	"time"

	"github.com/irfanekon/pokedexcli/internal/pokecache"
)

func main() {
	cfg := &config{
		commands: map[string]cliCommand{
			"exit": {
				name:        "exit",
				description: "Exit the Pokedex",
				callback:    commandExit,
			},
			"help": {
				name:        "help",
				description: "Displays a help message",
				callback:    commandHelp,
			},
			"map": {
				name:        "map",
				description: "Get the next page of location areas",
				callback:    commandMap,
			},
			"mapb": {
				name:        "mapb",
				description: "Get the previous page of location areas",
				callback:    commandMapb,
			},
			"explore": {
				name:        "explore",
				description: "Explore a location area for Pokemon",
				callback:    commandExplore,
			},
			"catch": {
				name:        "catch",
				description: "Catch a Pokemon",
				callback:    commandCatch,
			},
			"inspect": {
				name:        "inspect",
				description: "Inspect a caught Pokemon",
				callback:    commandInspect,
			},
			"pokedex": {
				name:        "pokedex",
				description: "List all caught Pokemon",
				callback:    commandPokedex,
			},
		},
		httpClient:    &http.Client{Timeout: 5 * time.Second},
		cache:         pokecache.NewCache(5 * time.Minute),
		caughtPokemon: make(map[string]Pokemon),
	}
	startRepl(cfg)
}