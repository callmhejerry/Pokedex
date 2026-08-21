package command

import "github.com/callmhejerry/pokedexcli/internal/models"

func InitializeConfig() *models.Config {
	commandRegistry := map[string]models.CliCommand{
		"exit": {
			Name:        "exit",
			Description: "Exit the pokedex",
			Callback:    commandExit,
		},
		"help": {
			Name:        "help",
			Description: "Displays a help message",
			Callback:    commandHelp,
		},
		"map": {
			Name:        "map",
			Description: "Displays the Names of location areas in the Pokemon world",
			Callback:    mapCommand,
		},
		"mapb": {
			Name:        "mapb",
			Description: "Displays the previous names of location area in the Pokemon world",
			Callback:    mapBCommand,
		},
		"explore": {
			Name:        "explore",
			Description: "Get the names of all the pokemons in a location area",
			Callback:    exploreCommand,
		},
		"catch": {
			Name:        "catch",
			Description: "catch some pokemon! Catching Pokemon adds them to the user's Pokedex",
			Callback:    CatchCommand,
		},
		"inspect": {
			Name:        "inspect",
			Description: "It takes the name of a Pokemon and prints the name, height, weight, stats and type(s) of the Pokemon",
			Callback:    InspectCommand,
		},
		"pokedex": {
			Name:        "pokedex",
			Description: "prints a list of all the names of the Pokemon the user has caught",
			Callback:    PokedexCommand,
		},
	}

	return &models.Config{
		CommandRegistry: commandRegistry,
	}
}
