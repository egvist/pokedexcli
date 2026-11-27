package main

import (
	"fmt"
)

func commandMap(cfg *config, args ...string) error {
	if cfg.Next == "" {
		fmt.Println("you're on the last page")
		return nil
	}

	locations, err := fetchLocations(cfg.Next)
	if err != nil {
		return err
	}

	/*
	res, err := http.Get(cfg.Next)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP request failed: %s", res.Status)
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	var locations locationAreaResponse

	err = json.Unmarshal(body, &locations)
	if err != nil {
		return err
	}
	*/

	for _, loc := range locations.Results {
		fmt.Println(loc.Name)
	}

	cfg.Next = locations.Next
	cfg.Previous = locations.Previous

	return nil
}