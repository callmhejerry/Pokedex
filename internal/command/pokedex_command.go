package command

import (
	"fmt"

	"github.com/callmhejerry/pokedexcli/internal/models"
)

func PokedexCommand(config *models.Config, args ...string) error {

	fmt.Println("Your Pokedex:")
	for key := range config.Pokedex {
		fmt.Printf(" - %s\n", key)
	}

	return nil
}
