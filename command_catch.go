package main

import (
	"fmt"
	"math/rand"
)

func commandCatch(cfg *config, args ...string) error {

	if len(args) == 0 {
		return fmt.Errorf("please provide a pokemon name")
	}

	name := args[0]

	fmt.Printf("Throwing a Pokeball at %s...\n", name)

	pokemon, err := fetchPokemon(name)
	if err != nil {
		return err
	}

	chance := 300 - pokemon.BaseExperience

	if chance < 5 {
		chance = 5
	}

	if chance > 95 {
		chance = 95
	}

	roll := rand.Intn(100)

	if roll >= chance {
		fmt.Printf("%s escaped!\n", name)
		return nil
	}

	cfg.Pokedex[name] = pokemon
	fmt.Printf("%s was caught!\n", name)
	return nil
}