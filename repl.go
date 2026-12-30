package main

import (
	"os"
	"fmt"
	"bufio"
	"strings"
)

type cliCommand struct {
	name string
	desc string
	callback func() error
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
	}
}

func cleanInput(text string) []string {
	s := strings.Fields(text)
	for i := 0; i < len(s); i++ {
		s[i] = strings.TrimSpace(strings.ToLower(s[i]))
	}
	return s
}

func startRepl() {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()

		words := cleanInput(scanner.Text())
		if len(words) == 0 {
			continue
		}

		commandName := words[0]
		command, ok := getCommands()[commandName]
		if !ok {
			fmt.Println("Unknown Command")
			continue
		}

		if err := command.callback(); err != nil {
			fmt.Println(err)
		}
	}
}
