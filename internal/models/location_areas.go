package models

import "fmt"

type LocationAreas struct {
	Id                 int                 `json:"id"`
	Name               string              `json:"name"`
	PockemonEncounters []PokemonEncounters `json:"pokemon_encounters"`
}

type PokemonEncounters struct {
	Pokemon Pokemon `json:"pokemon"`
}

type Pokemon struct {
	Name           string         `json:"name"`
	Url            string         `json:"url"`
	BaseExperience int            `json:"base_experience"`
	Height         int            `json:"height"`
	Weight         int            `json:"weight"`
	Stats          []PokemonStats `json:"stats"`
	Types          []PokemonTypes `json:"types"`
}

type PokemonStats struct {
	BaseStat int `json:"base_stat"`
	Effort   int `json:"effort"`
	Stat     struct {
		Name string `json:"name"`
		Url  string `json:"url"`
	} `json:"stat"`
}

func (ps PokemonStats) String() string {
	return fmt.Sprintf("  -%s: %d", ps.Stat.Name, ps.BaseStat)
}

type PokemonTypes struct {
	Slot int `json:"slot"`
	Type struct {
		Name string `json:"name"`
		Url  string `json:"url"`
	} `json:"type"`
}

func (pt PokemonTypes) String() string {
	return fmt.Sprintf("  -%s", pt.Type.Name)
}
