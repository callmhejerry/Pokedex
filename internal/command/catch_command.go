package command

import (
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"

	"github.com/callmhejerry/pokedexcli/internal/models"
)

const threshold = 100

func CatchCommand(config *models.Config, args ...string) error {
	if len(args) < 1 {
		return fmt.Errorf("Expected to find args to catch")
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", args[0])

	url := fmt.Sprintf("https://pokeapi.co/api/v2/pokemon/%s", args[0])

	pokemon, ok := config.Pokedex[args[0]]

	if !ok {
		response, err := http.Get(url)
		if err != nil {
			return err
		}
		defer response.Body.Close()

		jsonData, err := io.ReadAll(response.Body)

		if err != nil {
			return err
		}

		json.Unmarshal(jsonData, &pokemon)

	}

	rand := rand.Intn(pokemon.BaseExperience + threshold)
	if rand >= pokemon.BaseExperience {
		fmt.Printf("%s was caught!\n", args[0])
		fmt.Println("You may now inspect it with the inspect command.")
		config.Pokedex[args[0]] = pokemon
	} else {
		fmt.Printf("%s escaped!\n", args[0])
	}

	return nil
}
