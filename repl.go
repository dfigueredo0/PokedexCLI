package main

import (
	"os"
	"fmt"
	"bufio"
	"strings"

	"github.com/dfigueredo0/pokedexcli/internal/pokeapi"
)

type config struct {
	pokeapiClient	 pokeapi.Client
	nextLocationsURL *string
	prevLocationsURL *string
	caughtPokemon 	 map[string]pokeapi.Pokemon
}

type cliCommand struct {
	name 		string
	desc 		string
	callback 	func(*config, ...string) error
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand {
		"help" : {
			name: "help",
			desc: "Displays a help message",
			callback: commandHelp,
		},
		"exit": {
			name: "exit",
			desc: "Exit the Pokedex",
			callback: commandExit,
		},
		"map": {
			name: "map",
			desc: "Display 20 location areas in the Pokemon world",
			callback: commandMapf,
		},
		"mapb": {
			name: "mapb",
			desc: "Display the previous 20 locations in the Pokemon world",
			callback: commandMapb,
		},
		"explore": {
			name: "explore <location_name>",
			desc: "Explore a location",
			callback: commandExplore,
		},
		"catch": {
			name: "catch <pokemon_name>",
			desc: "Attempt to catch a pokemon",
			callback: commandCatch,
		},
		"inspect": {
			name: "inspect <pokemon_name>",
			desc: "View details about a caught Pokemon",
			callback: commandInspect,
		},
		"pokedex": {
			name: "pokedex",
			desc: "See all pokemon you have caught",
			callback: commandPokedex,
		},
	}
}

func cleanInput(text string) []string {
	s := strings.Fields(text)
	for i := 0; i < len(s); i++ {
		s[i] = strings.TrimSpace(strings.ToLower(s[i]))
	}
	return s
}

func startRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()

		words := cleanInput(scanner.Text())
		if len(words) == 0 {
			continue
		}

		commandName := words[0]
		args := []string{}
		if len(words) > 1 {
			args = words[1:]
		}

		command, ok := getCommands()[commandName]
		if !ok {
			fmt.Println("Unknown Command")
			continue
		}

		if err := command.callback(cfg, args...); err != nil {
			fmt.Println(err)
		}
	}
}
