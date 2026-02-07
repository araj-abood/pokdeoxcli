package utils

import (
	"fmt"
	"os"

	"araj.com/pokdeoxcli/config"
)

type CliCommands struct {
	Name        string
	Description string
	CallBackFn  func(config *config.ConfigStruct) error
}

var commandNameAndDescription = map[string]string{
	"exit": "Exit the Pokedex",
	"help": "Displays a help message",
	"map":  "retrieves 20 locations in pokemon",
	"mapb": "retrieves the previous page",
}

func commandExit(config *config.ConfigStruct) error {
	fmt.Println("Closing the Pokedex... Goodbye! ")
	os.Exit(0)

	return nil
}

func commandHelp(config *config.ConfigStruct) error {
	fmt.Print("Usage: \n\n")
	for commandName, commandDescription := range commandNameAndDescription {
		fmt.Printf("%s: %s\n", commandName, commandDescription)
	}
	return nil
}

func commandMap(config *config.ConfigStruct) error {
	config.CurrentPage += 1

	return nil
}

var Commands = map[string]CliCommands{
	"exit": {
		Name:        "exit",
		Description: commandNameAndDescription["exit"],
		CallBackFn:  commandExit,
	},
	"help": {
		Name:        "help",
		Description: commandNameAndDescription["help"],
		CallBackFn:  commandHelp,
	},
	"map": {
		Name:        "map",
		Description: commandNameAndDescription["map"],
		CallBackFn:  commandMap,
	},
	"mapb": {
		Name:        "mapb",
		Description: commandNameAndDescription["mapb"],
		CallBackFn:  commandMap,
	},
}
