package models

import "github.com/callmhejerry/pokedexcli/internal/pokecache"

type Config struct {
	CommandRegistry map[string]CliCommand
	MapCommand      struct {
		Next     *string
		Previous *string
	}
	Cache   pokecache.Cache
	Pokedex map[string]Pokemon
}
