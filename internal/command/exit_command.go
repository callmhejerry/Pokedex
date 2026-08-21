package command

import (
	"fmt"
	"os"

	"github.com/callmhejerry/pokedexcli/internal/models"
)

func commandExit(config *models.Config, args ...string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}
