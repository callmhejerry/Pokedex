package command

import (
	"fmt"

	"github.com/callmhejerry/pokedexcli/internal/models"
)

func commandHelp(config *models.Config, args ...string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println("")

	for _, command := range config.CommandRegistry {
		fmt.Printf("%s: %s\n", command.Name, command.Description)
	}
	return nil
}
