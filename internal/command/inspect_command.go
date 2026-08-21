package command

import (
	"fmt"

	"github.com/callmhejerry/pokedexcli/internal/models"
)

func InspectCommand(config *models.Config, args ...string) error {
	if len(args) < 1 {
		return fmt.Errorf("Expected args to be passed to inspect")
	}

	pokemonName := args[0]

	if pokemon, found := config.Pokedex[pokemonName]; found {
		fmt.Printf("Name: %s\n", pokemon.Name)
		fmt.Printf("Height: %d\n", pokemon.Height)
		fmt.Printf("Weight: %d\n", pokemon.Weight)
		fmt.Println("Stats:")
		for _, stat := range pokemon.Stats {
			fmt.Println(stat)
		}
		fmt.Println("Types:")
		for _, types := range pokemon.Types {
			fmt.Println(types)
		}
	} else {
		fmt.Println("you have not caught that pokemon")
	}

	return nil
}
