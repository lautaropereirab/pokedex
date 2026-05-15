package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strings"

	"github.com/lautaropereirab/pokedexcli/internal/pokeapi"
)

// Var
var commands map[string]cliCommand

var commandOrder = []string{
	"help",
	"exit",
	"map",
	"mapb",
	"explore",
	"catch",
	"inspect",
}

// Structs
type cliCommand struct {
	name        string
	description string
	callback    func(args ...string) error
}

type cliConfig struct {
	pokeapiClient        *pokeapi.Client
	nextLocationAreaURL  *string
	previousLocationArea *string
}

type Pokedex struct {
	PokemonCaught map[string]pokeapi.PokemonResponse
}

// Func
func cleanInput(text string) []string {
	text = strings.TrimSpace(text)
	text = strings.ToLower(text)
	return strings.Fields(text)
}

func calculateCatchChance(baseExperience int) int {
	chance := 100 - baseExperience/3

	if chance < 10 {
		return 10
	}

	if chance > 90 {
		return 90
	}

	return chance
}

func commandExit() error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp() error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()

	for _, name := range commandOrder {
		cmd := commands[name]
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}

	return nil
}

func commandMap(cfg *cliConfig) error {

	results, err := cfg.pokeapiClient.GetLocationAreas(cfg.nextLocationAreaURL)
	if err != nil {
		return err
	}

	for _, area := range results.Results {
		fmt.Println(area.Name)
	}

	cfg.nextLocationAreaURL = results.Next
	cfg.previousLocationArea = results.Previous

	return nil
}

func commandMapb(cfg *cliConfig) error {

	results, err := cfg.pokeapiClient.GetLocationAreas(cfg.previousLocationArea)
	if err != nil {
		return err
	}

	for _, area := range results.Results {
		fmt.Println(area.Name)
	}

	cfg.nextLocationAreaURL = results.Next
	cfg.previousLocationArea = results.Previous

	return nil
}

func commandExplore(cfg *cliConfig, areaName string) error {

	if areaName == "" {
		return fmt.Errorf("area name is required")
	}

	results, err := cfg.pokeapiClient.ExploreArea(areaName)
	if err != nil {
		return err
	}

	fmt.Printf("Exploring %s...\n", areaName)
	fmt.Println("Found Pokemon:")

	for _, encounter := range results.PokemonEncounters {
		fmt.Printf(" - %s\n", encounter.Pokemon.Name)
	}
	return nil
}

func commandCatch(cfg *cliConfig, p *Pokedex, pokemonName string) error {
	if pokemonName == "" {
		err := fmt.Errorf("pokemon name is required")
		return err
	}

	if _, ok := p.PokemonCaught[pokemonName]; ok {
		fmt.Printf("%s is already in your Pokedex\n", pokemonName)
		return nil
	}

	result, err := cfg.pokeapiClient.CatchPokemon(pokemonName)
	if err != nil {
		return err
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonName)

	catchingProb := calculateCatchChance(result.BaseExperience)
	roll := rand.Intn(100) + 1

	if roll <= catchingProb {
		fmt.Printf("%s was caught!\n", pokemonName)
		p.PokemonCaught[pokemonName] = result
		return nil
	}

	fmt.Printf("%s escaped!\n", pokemonName)
	return nil
}

func commandInspect(p *Pokedex, pokemonName string) error {
	if pokemonName == "" {
		err := fmt.Errorf("pokemon name is required")
		return err
	}

	pokemon, ok := p.PokemonCaught[pokemonName]
	if !ok {
		fmt.Printf("you have not caught %s yet", pokemonName)
		return nil
	}

	fmt.Printf("Name: %s\n", pokemon.Name)
	fmt.Printf("Height: %d\n", pokemon.Height)
	fmt.Printf("Weight: %d\n", pokemon.Weight)
	fmt.Println("Stats:")
	for _, stat := range pokemon.Stats {
		fmt.Printf(" - %s: %d\n", stat.Stat.Name, stat.BaseStat)
	}
	fmt.Println("Type:")
	for _, pokemonType := range pokemon.Types {
		fmt.Printf(" - %s\n", pokemonType.Type.Name)
	}
	return nil
}

func commandPokedex(p *Pokedex) error {
	if len(p.PokemonCaught) == 0 {
		fmt.Println("You don't have any Pokemon yet!")
		return nil
	}

	fmt.Println("Your Pokedex:")
	for _, pokemons := range p.PokemonCaught {
		fmt.Printf(" - %s\n", pokemons.Name)
	}
	return nil
}

// Main
func main() {

	cfg := &cliConfig{
		pokeapiClient: pokeapi.NewClient(),
	}

	pokedex := &Pokedex{
		PokemonCaught: make(map[string]pokeapi.PokemonResponse),
	}

	commands = map[string]cliCommand{
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback: func(args ...string) error {
				return commandHelp()
			},
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback: func(args ...string) error {
				return commandExit()
			},
		},
		"map": {
			name:        "map",
			description: "Displays the names of 20 location areas in the Pokemon world",
			callback: func(args ...string) error {
				return commandMap(cfg)
			},
		},
		"mapb": {
			name:        "mapb",
			description: "Displays the previos shown names of 20 location areas in the Pokemon world",
			callback: func(args ...string) error {
				return commandMapb(cfg)
			},
		},
		"explore": {
			name:        "explore",
			description: "Displays all the Pokémon located in a given area",
			callback: func(args ...string) error {
				if len(args) == 0 {
					return fmt.Errorf("Usage: explore <area-name>")
				}
				return commandExplore(cfg, args[0])
			},
		},
		"catch": {
			name:        "catch",
			description: "Catching a Pokemon adds them to the user's Pokedex",
			callback: func(args ...string) error {
				if len(args) == 0 {
					return fmt.Errorf("Usage: explore <pokemon-name>")
				}
				return commandCatch(cfg, pokedex, args[0])
			},
		},
		"inspect": {
			name:        "inspect",
			description: "Permit players to view detailed information about a Pokémon only if it has been previously encountered",
			callback: func(args ...string) error {
				if len(args) == 0 {
					return fmt.Errorf("Usage: inspect <pokemon-name>")
				}
				return commandInspect(pokedex, args[0])
			},
		},
		"pokedex": {
			name:        "pokedex",
			description: "Display a list of all Pokémon that the player has capture",
			callback: func(args ...string) error {
				if len(args) > 0 {
					return fmt.Errorf("Usage: pokedex")
				}
				return commandPokedex(pokedex)
			},
		},
	}

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")

		if !scanner.Scan() {
			break
		}

		userInput := scanner.Text()
		finalInput := cleanInput(userInput)

		if len(finalInput) == 0 {
			continue
		}
		args := finalInput[1:]

		cmd, exists := commands[finalInput[0]]

		if !exists {
			fmt.Println("Unknown command")
			continue
		}

		err := cmd.callback(args...)
		if err != nil {
			fmt.Println(err)
		}
	}
}
