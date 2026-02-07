package main

import (
	"bufio"
	"fmt"
	"os"

	"araj.com/pokdeoxcli/utils"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedox > ")
		scanner.Scan()
		text := scanner.Text()

		wordSlice := utils.CleanInput(text)

		firstWord := wordSlice[0]

		fmt.Printf("Your command was: <%s>\n", firstWord)
	}
}
