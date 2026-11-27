package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/egvist/pokedexcli/internal/pokecache"
)

var cache = pokecache.NewCache(5 * time.Minute)

type locationAreaResponse struct {
	Next string `json:"next"`
	Previous string `json:"previous"`
	Results []struct {
		Name string `json:"name"`
		URL string `json:"url"`
	} `json:"results"`

}

type Pokemon struct {
	Name string `json:"name"`
	BaseExperience int `json:"base_experience"`
	Height int `json:"height"`
	Weight int `json:"weight"`

    Stats []struct {
        BaseStat int `json:"base_stat"`

        Stat struct {
            Name string `json:"name"`
        } `json:"stat"`

    } `json:"stats"`

    Types []struct {
        Type struct {
            Name string `json:"name"`
        } `json:"type"`
    } `json:"types"`
}

type locationDetailResponse struct {

	Name string `json:"name"`
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`

}


func fetchLocations(url string) (locationAreaResponse, error) {
    var locations locationAreaResponse

	body, fromCache, err := fetchData(url)
	if err != nil {
		return locations, err
	}

	if err := json.Unmarshal(body, &locations); err != nil {
		return locations, err
	}

	if !fromCache {
		cache.Add(url, body)
	}

    return locations, nil
}

func fetchData(url string) ([]byte, bool, error) {
    if data, found := cache.Get(url); found {
        return data, true, nil
    }

    res, err := http.Get(url)
    if err != nil {
        return nil, false, err
    }
    defer res.Body.Close()

    if res.StatusCode != http.StatusOK {
        return nil, false, fmt.Errorf(
            "HTTP request failed: %s", res.Status,
        )
    }

    body, err := io.ReadAll(res.Body)
    if err != nil {
        return nil, false, err
    }

    return body, false, nil
}


func fetchPokemon(name string) (Pokemon, error) {
	var pokemon Pokemon

	url := "https://pokeapi.co/api/v2/pokemon/" + name

	body, fromCache, err := fetchData(url)

	if err != nil {
		return pokemon, err
	}

	if err := json.Unmarshal(body, &pokemon); err != nil {
		return pokemon, err
	}

	if !fromCache {
		cache.Add(url, body)
	}

	return pokemon, nil

}