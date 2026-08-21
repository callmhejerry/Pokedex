package command

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/callmhejerry/pokedexcli/internal/models"
)

func mapCommand(config *models.Config, args ...string) error {
	url := "https://pokeapi.co/api/v2/location-area"
	if config.MapCommand.Next != nil {
		url = *config.MapCommand.Next
	}
	return makeMapApiCall(config, url)
}

func mapBCommand(config *models.Config, args ...string) error {
	url := "https://pokeapi.co/api/v2/location-area"
	if config.MapCommand.Previous == nil {
		fmt.Println("you're on the first page")
		return makeMapApiCall(config, url)
	} else {
		url = *config.MapCommand.Previous
		return makeMapApiCall(config, url)
	}
}

func makeMapApiCall(config *models.Config, url string) error {
	var locations []models.LocationAreas

	if value, ok := config.Cache.Get(url); ok {
		fmt.Printf("---Found cache value for %s---\n", url)
		if err := json.Unmarshal(value, &locations); err != nil {
			return err
		}

	} else {
		var apiResult models.ApiResult[models.LocationAreas]

		response, err := http.Get(url)
		if err != nil {
			return err
		}
		if response.StatusCode < 200 || response.StatusCode > 299 {
			return errors.New(response.Status)
		}

		defer response.Body.Close()
		jsonData, err := io.ReadAll(response.Body)

		if err != nil {
			return err
		}

		if err := json.Unmarshal(jsonData, &apiResult); err != nil {
			return err
		}
		locations = apiResult.Results

		if jsonString, err := json.Marshal(locations); err == nil {
			config.Cache.Add(url, jsonString)
		}

		config.MapCommand.Next = apiResult.Next
		config.MapCommand.Previous = apiResult.Previous
	}

	for _, location := range locations {
		fmt.Println(location.Name)
	}

	return nil
}
