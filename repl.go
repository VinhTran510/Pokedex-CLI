package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"strings"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*config, ...string) error
}

type config struct {
	Next       *string
	Previous   *string
	pokeClient Client
	pokedex    Pokedex
}

func getCommands(cfg *config, args ...string) map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Display a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Displays 20 location areas in the Pokemon world",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Display the previous 20 location areas in the Pokemon world",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "List all of the Pokemon in a given location",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Catching Pokemon!",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Inspect caught Pokemon",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "List of allthe names of the Pokemon the user has caught",
			callback:    commandPokedex,
		},
	}
}

func cleanInput(text string) []string {
	result := strings.Fields(text)
	for i := 0; i < len(result); i++ {
		result[i] = strings.ToLower(result[i])
	}
	return result

}

func commandExit(cfg *config, args ...string) error {
	fmt.Print("Closing the Pokedex... Goodbye!\n")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *config, args ...string) error {
	fmt.Print("Welcome to the Pokedex!\nUsage:\n\n")
	for _, cmd := range getCommands(cfg) {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}
	return nil
}

//https://pokeapi.co/api/v2/location-area

func commandMap(cfg *config, args ...string) error {
	var url string
	if cfg.Next == nil {
		url = "https://pokeapi.co/api/v2/location-area?limit=20&offset=0"
	} else {
		url = *cfg.Next
	}

	if val, ok := cfg.pokeClient.cache.Get(url); ok { // If it does exist
		var locationResponse LocationAreasResponse
		err := json.Unmarshal(val, &locationResponse)
		if err != nil { //If unmarshal has an err
			return err
		}
		for i := 0; i < len(locationResponse.Results); i++ { // Prints out the 20
			fmt.Println(locationResponse.Results[i].Name)
		}
		cfg.Previous = locationResponse.Previous
		cfg.Next = locationResponse.Next
		return nil
	}

	res, err := http.Get(url)
	if err != nil {
		return err
	}
	body, err := io.ReadAll(res.Body)
	defer res.Body.Close()

	cfg.pokeClient.cache.Add(url, body)

	var locationResponse LocationAreasResponse
	err = json.Unmarshal(body, &locationResponse)
	if err != nil {
		return err
	}
	for i := 0; i < len(locationResponse.Results); i++ {
		fmt.Println(locationResponse.Results[i].Name)
	}
	cfg.Previous = locationResponse.Previous
	cfg.Next = locationResponse.Next

	return nil

}

func commandMapb(cfg *config, args ...string) error {
	if cfg.Previous == nil {
		fmt.Println("you're on the first page")
		return nil
	}
	url := *cfg.Previous

	if val, ok := cfg.pokeClient.cache.Get(url); ok { // If it does exist
		var locationResponse LocationAreasResponse
		err := json.Unmarshal(val, &locationResponse)
		if err != nil { //If unmarshal has an err
			return err
		}
		for i := 0; i < len(locationResponse.Results); i++ { // Prints out the 20
			fmt.Println(locationResponse.Results[i].Name)
		}
		cfg.Previous = locationResponse.Previous
		cfg.Next = locationResponse.Next
		return nil
	}

	res, err := http.Get(url)
	if err != nil {
		return err
	}
	body, err := io.ReadAll(res.Body)
	defer res.Body.Close()

	cfg.pokeClient.cache.Add(url, body)

	var locationResponse LocationAreasResponse
	err = json.Unmarshal(body, &locationResponse)
	if err != nil {
		return err
	}
	for i := 0; i < len(locationResponse.Results); i++ {
		fmt.Println(locationResponse.Results[i].Name)
	}
	cfg.Previous = locationResponse.Previous
	cfg.Next = locationResponse.Next

	return nil
}

func commandExplore(cfg *config, args ...string) error {
	var url string
	url = "https://pokeapi.co/api/v2/location-area/" + args[0]

	if val, ok := cfg.pokeClient.cache.Get(url); ok { //Cache
		var locationArea LocationArea
		err := json.Unmarshal(val, &locationArea)
		if err != nil {
			return err
		}

		//Print Results
		fmt.Printf("Exploring %s...\nFound Pokemon:", args[0])
		for i := 0; i < len(locationArea.PokemonEncounters); i++ {
			fmt.Printf("- %s\n", locationArea.PokemonEncounters[i].Pokemon.Name)
		}
		return nil
	}

	//if a cache miss
	res, err := http.Get(url)
	if err != nil {
		return err
	}
	body, err := io.ReadAll(res.Body)
	defer res.Body.Close()
	cfg.pokeClient.cache.Add(url, body)

	var locationArea LocationArea
	err = json.Unmarshal(body, &locationArea)
	if err != nil {
		return err
	}

	//Print Results
	fmt.Printf("Exploring %s...\nFound Pokemon:\n", args[0])
	for i := 0; i < len(locationArea.PokemonEncounters); i++ {
		fmt.Printf("- %s\n", locationArea.PokemonEncounters[i].Pokemon.Name)
	}
	return nil
}

func commandCatch(cfg *config, args ...string) error {
	fmt.Printf("\nThrowing a Pokeball at %s...\n", args[0])
	url := "https://pokeapi.co/api/v2/pokemon/" + args[0]
	res, err := http.Get(url)
	if err != nil {
		return err
	}
	body, err := io.ReadAll((res.Body))
	defer res.Body.Close()

	var pokemon Pokemon
	err = json.Unmarshal(body, &pokemon)
	if err != nil {
		return err
	}
	if successfulCatch(pokemon.BaseExperience) {
		fmt.Printf("%s was caught!\n", pokemon.Name)
		cfg.pokedex.Caught[pokemon.Name] = pokemon

	} else {
		fmt.Printf("%s escaped\n", pokemon.Name)
	}

	return nil
}

func successfulCatch(base_exp int) bool {
	maxChance := 0.99
	minChance := 0.01
	ratio := float64(base_exp) / 608
	chance := maxChance - (maxChance-minChance)*(ratio)
	roll := rand.Float64()
	if roll < chance {
		return true
	} else {
		return false
	}
}

func commandInspect(cfg *config, args ...string) error {
	if _, ok := cfg.pokedex.Caught[args[0]]; !ok {
		fmt.Printf("\n%s has not been caught yet\n", args[0])
		return nil
	}

	pokemon := cfg.pokedex.Caught[args[0]]

	fmt.Printf("Name: %s\n", pokemon.Name)
	fmt.Printf("Height: %v\n", pokemon.Height)
	fmt.Printf("Weight: %v\n", pokemon.Weight)
	fmt.Printf("Stats:\n")
	for _, val := range pokemon.Stats {
		fmt.Printf("\t-%s: %d\n", val.Stat.Name, val.BaseStat)
	}
	fmt.Printf("Types:\n")
	for _, val := range pokemon.Types {
		fmt.Printf("\t-%s\n", val.PokeType.Name)
	}

	return nil
}

func commandPokedex(cfg *config, args ...string) error {
	fmt.Println("Your Pokedex:")
	for _, val := range cfg.pokedex.Caught {
		fmt.Printf("\t-%s\n", val.Name)
	}
	return nil
}
