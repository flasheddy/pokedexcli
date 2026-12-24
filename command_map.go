package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// LocAreaRes maps the response of PokeAPI location area list,
// Next, Previous ared used in config for pagination,
// LocArea are consumed by commandMap, and commandMapb.
type LocAreaRes struct {
	Count    int       `json:"count"`
	Next     string    `json:"next"`
	Previous string    `json:"previous"`
	Results  []LocArea `json:"results"`
}

type LocArea struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

// commandMap displays the names of 20 location areas in Pokemon world.
func commandMap(cfg *config) error {
	res, err := http.Get(cfg.nextUrl)
	if err != nil {
		return fmt.Errorf("error making request: %v", err)
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return fmt.Errorf("error reading response body: %v", err)
	}

	locAreaRes := LocAreaRes{}
	err = json.Unmarshal(body, &locAreaRes)
	if err != nil {
		return fmt.Errorf("error unmarshaling json: %v", err)
	}

	cfg.nextUrl = locAreaRes.Next     // Set the url for the next map
	cfg.lastUrl = locAreaRes.Previous // Set the url for the mapb

	for _, locArea := range locAreaRes.Results {
		fmt.Println(locArea.Name)
	}

	return nil
}

// commandMapb displays back the names of 20 location areas in Pokemon world.
func commandMapb(cfg *config) error {
	if cfg.lastUrl == "" {
		fmt.Println("You're on the first page")
		return nil
	}

	res, err := http.Get(cfg.lastUrl)
	if err != nil {
		return fmt.Errorf("error making request: %v", err)
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return fmt.Errorf("error reading response body: %v", err)
	}

	locAreaRes := LocAreaRes{}
	err = json.Unmarshal(body, &locAreaRes)
	if err != nil {
		return fmt.Errorf("error unmarshaling json: %v", err)
	}

	cfg.nextUrl = locAreaRes.Next     // Set the url for the map
	cfg.lastUrl = locAreaRes.Previous // Set the url for the next mapb

	for _, locArea := range locAreaRes.Results {
		fmt.Println(locArea.Name)
	}

	return nil
}
