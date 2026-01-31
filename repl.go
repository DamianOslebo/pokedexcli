package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"strings"

	"github.com/damianoslebo/pokedexcli/internal/pokecache"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*Config) error
}

type Locations struct {
	Count    int
	Next     string
	Previous string
	Results  []Location
}

type Location struct {
	Name string
	Url  string
}

type LocationInfo struct {
	Pokemon_encounters []encounters
}

type encounters struct {
	Pokemon pokemonFound
}

type pokemonFound struct {
	Name string
	Url  string
}

type Pokemon struct {
	Name            string
	Base_experience int
	Height          int
	Weight          int
	Stats           []PokemonStat
	Types           []PokemonType
}

type PokemonStat struct {
	Base_stat int
	Stat      struct {
		Name string
	}
}

type PokemonType struct {
	Type struct {
		Name string
	}
}

type Config struct {
	PreviousUrl string
	NextUrl     string
	Cache       pokecache.Cache
	CommandArg  string
	Pokedex     map[string]Pokemon
}

var commandList = map[string]cliCommand{}

func cleanInput(text string) []string {
	res_str := make([]string, 0)
	res_str = strings.Fields(text)
	for i, s := range res_str {
		res_str[i] = strings.ToLower(s)
	}
	return res_str
}

func commandExit(C *Config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(C *Config) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Printf("Usage: \n\n")

	for _, cmd := range commandList {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}

	return nil
}

func commandMap(C *Config) error {
	locUrl := "https://pokeapi.co/api/v2/location-area/"
	if C.NextUrl != "" {
		locUrl = C.NextUrl
	}
	dat, ok := C.Cache.Get(locUrl)
	if !ok {
		resp, err := http.Get(locUrl)
		if err != nil {
			return err
		}
		dat, err = io.ReadAll(resp.Body)
		if err != nil {
			return err
		}
	}
	locs := Locations{}
	err := json.Unmarshal(dat, &locs)
	if err != nil {
		return err
	}
	for _, loc := range locs.Results {
		fmt.Printf("%s\n", loc.Name)
	}
	C.NextUrl = locs.Next
	C.PreviousUrl = locs.Previous
	C.Cache.Add(locUrl, dat)
	return nil
}

func commandMapb(C *Config) error {
	locUrl := "https://pokeapi.co/api/v2/location-area/"
	if C.PreviousUrl == "" {
		return fmt.Errorf("you're on the first page")
	}
	dat, ok := C.Cache.Get(locUrl)
	if !ok {
		resp, err := http.Get(locUrl)
		if err != nil {
			return err
		}
		dat, err = io.ReadAll(resp.Body)
		if err != nil {
			return err
		}
	}
	locs := Locations{}
	err := json.Unmarshal(dat, &locs)
	if err != nil {
		return err
	}
	for _, loc := range locs.Results {
		fmt.Printf("%s\n", loc.Name)
	}
	C.NextUrl = locs.Next
	C.PreviousUrl = locs.Previous
	C.Cache.Add(locUrl, dat)
	return nil
}

func commandExplore(C *Config) error {
	if len(C.CommandArg) < 1 {
		return fmt.Errorf("What area are you going to explore?")
	}
	locUrl := "https://pokeapi.co/api/v2/location-area/" + C.CommandArg
	if C.NextUrl != "" {
		locUrl = C.NextUrl
	}
	dat, ok := C.Cache.Get(locUrl)
	if !ok {
		resp, err := http.Get(locUrl)
		if err != nil {
			return err
		}
		dat, err = io.ReadAll(resp.Body)
		if err != nil {
			return err
		}
	}
	locs := LocationInfo{}
	err := json.Unmarshal(dat, &locs)
	if err != nil {
		return err
	}
	for _, enc := range locs.Pokemon_encounters {
		fmt.Printf("- %s\n", enc.Pokemon.Name)
	}
	C.CommandArg = ""
	C.Cache.Add(locUrl, dat)
	return nil
}

func commandCatch(C *Config) error {
	if len(C.CommandArg) < 1 {
		return fmt.Errorf("What pokemon are you trying to catch?")
	}
	locUrl := "https://pokeapi.co/api/v2/pokemon/" + C.CommandArg
	if C.NextUrl != "" {
		locUrl = C.NextUrl
	}
	dat, ok := C.Cache.Get(locUrl)
	if !ok {
		resp, err := http.Get(locUrl)
		if err != nil {
			return err
		}
		dat, err = io.ReadAll(resp.Body)
		if err != nil {
			return err
		}
	}
	poke := Pokemon{}
	err := json.Unmarshal(dat, &poke)
	if err != nil {
		return err
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", poke.Name)
	catchChance := -0.0025*float32(poke.Base_experience) + .95

	if rand.Float32() < catchChance {
		fmt.Printf("%s was caught!\n", poke.Name)
		C.Pokedex[poke.Name] = poke
	} else {
		fmt.Printf("%s escaped!\n", poke.Name)
	}

	C.CommandArg = ""
	C.Cache.Add(locUrl, dat)
	return nil
}

func commandInspect(C *Config) error {
	if len(C.CommandArg) < 1 {
		return fmt.Errorf("What pokemon are you to trying to examine?")
	}
	poke, ok := C.Pokedex[C.CommandArg]
	if !ok {
		C.CommandArg = ""
		return fmt.Errorf("you have not caught that pokemon")
	}
	fmt.Printf("Name: %s\n", poke.Name)
	fmt.Printf("Height: %d\n", poke.Height)
	fmt.Printf("Weight: %d\nStats:\n", poke.Weight)
	for _, stat := range poke.Stats {
		fmt.Printf("\t-%s: %d\n", stat.Stat.Name, stat.Base_stat)
	}
	fmt.Println("Types:")

	for _, t := range poke.Types {
		fmt.Printf("\t-%s\n", t.Type.Name)
	}

	C.CommandArg = ""
	return nil
}

func commandPokedex(C *Config) error {
	if len(C.Pokedex) < 1 {
		return fmt.Errorf("You need to catch some pokemon, you have none!")
	}

	fmt.Println("Your Pokedex:")
	for _, poke := range C.Pokedex {
		fmt.Printf("\t- %s\n", poke.Name)
	}
	C.CommandArg = ""
	return nil
}
