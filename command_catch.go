package main

import (
	"fmt"
	"math/rand"
)

func commandCatch(cfg *config, args ...string) error {
	if len(args) == 0 {
		fmt.Println("usage: catch <pokemon-name>")
		return nil
	}

	pokemonName := args[0]
	url := "https://pokeapi.co/api/v2/pokemon/" + pokemonName

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonName)

	pokemon, err := getPokemon(cfg, url)
	if err != nil {
		return err
	}

	// Calculate catch probability based on base experience
	// Higher base experience = harder to catch
	// Using a formula: catch chance = max(10, 100 - base_experience/2)
	catchChance := 100 - pokemon.BaseExperience/2
	if catchChance < 10 {
		catchChance = 10
	}
	if catchChance > 90 {
		catchChance = 90
	}

	roll := rand.Intn(100) + 1

	if roll <= catchChance {
		fmt.Printf("%s was caught!\n", pokemonName)
		cfg.caughtPokemon[pokemonName] = *pokemon
	} else {
		fmt.Printf("%s escaped!\n", pokemonName)
	}

	return nil
}