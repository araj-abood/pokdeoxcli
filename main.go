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
		secondArgumnet := ""

		command, ok := utils.Commands[firstWord]

		if !ok {
			fmt.Println("Unknown command")
			continue
		}

		if len(wordSlice) > 1 {
			secondArgumnet = wordSlice[1]
		}

		err := command.CallBackFn(config.Config, secondArgumnet)

		if err != nil {
			fmt.Printf("%v\n", err)
		}
	}
}
