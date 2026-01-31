package main

import (
	"bufio"
	"fmt"
	"os"
	"time"

	"github.com/damianoslebo/pokedexcli/internal/pokecache"
)

func main() {

	scanner := bufio.NewScanner(os.Stdin)
	commandList = map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Displays a list of locations within Pokemon world",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Goes back to previous list of locations within Pokemon world",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "Display a list of Pokemon encountered in the given area",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Attempt to catch a Pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Look at stats for a caught Pokemon",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Display a list of all your caught Pokeman",
			callback:    commandPokedex,
		},
	}
	var config Config
	config.Cache = *pokecache.NewCache(5 * time.Second)
	config.Pokedex = make(map[string]Pokemon)
	for {
		fmt.Print("Pokedex > ")
		if !scanner.Scan() || len(scanner.Text()) < 1 {
			continue
		}
		tokens := cleanInput(scanner.Text())

		cmd, ok := commandList[tokens[0]]
		if !ok {
			fmt.Println("Unknown command")
			continue
		}
		if len(tokens) > 1 {
			config.CommandArg = tokens[1]
		}
		err := cmd.callback(&config)
		if err != nil {
			fmt.Println(err)
		}
	}
}
