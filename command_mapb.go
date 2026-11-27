package main

import (
	"fmt"
)

func commandMapb(cfg *config, args ...string) error {
	if cfg.Previous == "" {
		fmt.Println("you're on the first page")
		return nil
	}
	locations, err := fetchLocations(cfg.Previous)
	if err != nil {
		return err
	}

	/*
	res,  err := http.Get(cfg.Previous)

	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode > 299 {
		return fmt.Errorf("HTTP request failed: %s", res.Status)
	}

	body, err := io.ReadAll(res.Body)
	
	if err != nil {
		return err
	}
	

	locations := locationAreaResponse{}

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