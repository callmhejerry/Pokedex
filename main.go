package main

import (
	"bufio"
	"fmt"
	"os"
	"time"

	"github.com/callmhejerry/pokedexcli/internal/command"
	"github.com/callmhejerry/pokedexcli/internal/models"
	"github.com/callmhejerry/pokedexcli/internal/pokecache"
	"github.com/callmhejerry/pokedexcli/internal/util"
)

func main() {
	config := command.InitializeConfig()
	config.Cache = *pokecache.NewCache(5 * time.Second)
	config.Pokedex = make(map[string]models.Pokemon)

	for {
		fmt.Print("Pokedex > ")
		bufScanner := bufio.NewScanner(os.Stdin)
		bufScanner.Scan()
		scannedText := bufScanner.Text()

		cleanedInputs := util.CleanInput(scannedText)

		if len(cleanedInputs) > 0 {
			command := cleanedInputs[0]
			if command, ok := config.CommandRegistry[command]; ok {
				command.Callback(config, cleanedInputs[1:]...)
			} else {
				fmt.Println(ok)
				fmt.Println("Unknown command")
			}
		}
	}

}
