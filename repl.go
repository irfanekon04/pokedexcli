package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/irfanekon/pokedexcli/internal/pokecache"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*config, ...string) error
}

type LocationAreaResponse struct {
	Count    int     `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

type LocationAreaDetailResponse struct {
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

type Pokemon struct {
	Name           string `json:"name"`
	BaseExperience int    `json:"base_experience"`
	Height         int    `json:"height"`
	Weight         int    `json:"weight"`
	Stats          []struct {
		BaseStat int `json:"base_stat"`
		Stat     struct {
			Name string `json:"name"`
		} `json:"stat"`
	} `json:"stats"`
	Types []struct {
		Type struct {
			Name string `json:"name"`
		} `json:"type"`
	} `json:"types"`
}

type config struct {
	commands        map[string]cliCommand
	nextLocations   *string
	prevLocations   *string
	httpClient      *http.Client
	cache           *pokecache.Cache
	caughtPokemon   map[string]Pokemon
}

func cleanInput(text string) []string {
	words := strings.Fields(strings.ToLower(strings.TrimSpace(text)))
	return words
}

func startRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		if !scanner.Scan() {
			break
		}
		input := scanner.Text()
		words := cleanInput(input)
		if len(words) == 0 {
			continue
		}
		commandName := words[0]
		args := words[1:]
		cmd, exists := cfg.commands[commandName]
		if !exists {
			fmt.Println("Unknown command")
			continue
		}
		err := cmd.callback(cfg, args...)
		if err != nil {
			fmt.Println(err)
		}
	}
}

func getLocationAreas(cfg *config, url string) (*LocationAreaResponse, error) {
	// Check cache first
	if cachedData, ok := cfg.cache.Get(url); ok {
		fmt.Printf("cache hit: %s\n", url)
		var data LocationAreaResponse
		if err := json.Unmarshal(cachedData, &data); err != nil {
			return nil, err
		}
		return &data, nil
	}

	fmt.Printf("cache miss: %s\n", url)
	resp, err := cfg.httpClient.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var data LocationAreaResponse
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, err
	}

	// Cache the response
	cfg.cache.Add(url, body)

	return &data, nil
}

func getLocationAreaDetail(cfg *config, url string) (*LocationAreaDetailResponse, error) {
	// Check cache first
	if cachedData, ok := cfg.cache.Get(url); ok {
		fmt.Printf("cache hit: %s\n", url)
		var data LocationAreaDetailResponse
		if err := json.Unmarshal(cachedData, &data); err != nil {
			return nil, err
		}
		return &data, nil
	}

	fmt.Printf("cache miss: %s\n", url)
	resp, err := cfg.httpClient.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var data LocationAreaDetailResponse
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, err
	}

	// Cache the response
	cfg.cache.Add(url, body)

	return &data, nil
}

func getPokemon(cfg *config, url string) (*Pokemon, error) {
	// Check cache first
	if cachedData, ok := cfg.cache.Get(url); ok {
		fmt.Printf("cache hit: %s\n", url)
		var data Pokemon
		if err := json.Unmarshal(cachedData, &data); err != nil {
			return nil, err
		}
		return &data, nil
	}

	fmt.Printf("cache miss: %s\n", url)
	resp, err := cfg.httpClient.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var data Pokemon
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, err
	}

	// Cache the response
	cfg.cache.Add(url, body)

	return &data, nil
}