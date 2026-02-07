package main

import (
	"bufio"
	"fmt"
	"os"

	"araj.com/pokdeoxcli/config"
	"araj.com/pokdeoxcli/utils"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("Welcome to the Pokedex!")
	for {
		fmt.Print("Pokedox > ")
		scanner.Scan()
		text := scanner.Text()

		wordSlice := utils.CleanInput(text)

		firstWord := wordSlice[0]

		command, ok := utils.Commands[firstWord]

		if !ok {
			fmt.Println("Unknown command")
			continue
		}

		err := command.CallBackFn(config.Config)

		if err != nil {
			fmt.Printf("%v", err)
		}
	}
}
