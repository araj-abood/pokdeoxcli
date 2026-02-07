package utils

import (
	"fmt"
	"os"
)

type CliCommands struct {
	Name        string
	Description string
	CallBackFn  func() error
}

var commandNameAndDescription = map[string]string{
	"exit": "Exit the Pokedex",
	"help": "Displays a help message",
}

func commandExit() error {
	fmt.Println("Closing the Pokedex... Goodbye! ")
	os.Exit(0)

	return nil
}

func commandHelp() error {
	fmt.Print("Usage: \n\n")
	for commandName, commandDescription := range commandNameAndDescription {
		fmt.Printf("%s: %s\n", commandName, commandDescription)
	}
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
}
