package main

import (
    "encoding/json"
    "fmt"
)

func commandExplore(cfg *config, args ...string) error {
    if len(args) == 0 {
        return fmt.Errorf("please provide a location area")
    }

    areaName := args[0]
    url := "https://pokeapi.co/api/v2/location-area/" + areaName

    body, fromCache, err := fetchData(url)
    if err != nil {
        return err
    }

    var location locationDetailResponse

    if err := json.Unmarshal(body, &location); err != nil {
        return err
    }

    if !fromCache {
        cache.Add(url, body)
    }

    fmt.Printf("Exploring %s...\n", areaName)
    fmt.Println("Found Pokemon:")

    for _, encounter := range location.PokemonEncounters {
        fmt.Println(" -", encounter.Pokemon.Name)
    }

    return nil
}