package command

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/callmhejerry/pokedexcli/internal/models"
)

func exploreCommand(config *models.Config, args ...string) error {
	if len(args) < 1 {
		return fmt.Errorf("Expected argument to explore, but none found")
	}
	url := fmt.Sprintf("https://pokeapi.co/api/v2/location-area/%s", args[0])

	var locations models.LocationAreas

	fmt.Printf("Exploring %s...\n", args[0])

	if cachedValue, found := config.Cache.Get(url); found {
		fmt.Println("Found Pokemon:")
		json.Unmarshal(cachedValue, &locations)

	} else {
		response, err := http.Get(url)

		if err != nil {
			return err
		}

		defer response.Body.Close()

		jsonData, err := io.ReadAll(response.Body)

		if err != nil {
			return err
		}

		config.Cache.Add(url, jsonData)
		json.Unmarshal(jsonData, &locations)
	}

	for _, pokemon := range locations.PockemonEncounters {
		fmt.Printf(" - %s\n", pokemon.Pokemon.Name)
	}
	return nil
}
