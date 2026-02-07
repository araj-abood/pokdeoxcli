package utils

import (
	"fmt"
	"math/rand/v2"
	"os"

	"araj.com/pokdeoxcli/api"
	"araj.com/pokdeoxcli/config"
)

var cachedPokemons = make(map[string]api.Pokemon)

type CliCommands struct {
	Name        string
	Description string
	CallBackFn  func(config *config.ConfigStruct, firstArg string) error
}

var commandNameAndDescription = map[string]string{
	"exit":    "Exit the Pokedex",
	"help":    "Displays a help message",
	"map":     "retrieves 20 locations in pokemon",
	"mapb":    "retrieves the previous page",
	"explore": "explore -location Explores a particular location",
	"catch":   "catch --name catches a pokemon",
	"inspect": "inspet --name inspects a catch pokemon",
	"pokdeox": "print all catched pokemons",
}

func commandExit(config *config.ConfigStruct, firstArg string) error {
	fmt.Println("Closing the Pokedex... Goodbye! ")
	os.Exit(0)

	return nil
}

func commandHelp(config *config.ConfigStruct, firstArg string) error {
	fmt.Print("Usage: \n\n")
	for commandName, commandDescription := range commandNameAndDescription {
		fmt.Printf("%s: %s\n", commandName, commandDescription)
	}
	return nil
}

func commandMap(config *config.ConfigStruct, firstArg string) error {
	data, err := api.GetPokemonLocations(config.NextPage)
	if err != nil {
		return err
	}

	for _, location := range data.Results {
		fmt.Printf("%s\n", location.Name)
	}

	config.PreviousPage = data.Previous
	config.NextPage = data.Next

	return nil
}

func commandMapB(config *config.ConfigStruct, firstArg string) error {
	data, err := api.GetPokemonLocations(config.PreviousPage)
	if err != nil {
		return err
	}

	for _, location := range data.Results {
		fmt.Printf("%s\n", location.Name)
	}

	config.PreviousPage = data.Previous
	config.NextPage = data.Next

	return nil
}

func commandExplore(config *config.ConfigStruct, location string) error {
	data, err := api.GetPokemonLocation(location)
	if err != nil {
		return err
	}

	fmt.Print("Found Pokemon:\n")
	for _, pokemon := range data.PokemonEncounters {
		fmt.Printf("- %s\n", pokemon.Pokemon.Name)
	}

	return nil
}

func commandCatch(config *config.ConfigStruct, name string) error {

	fmt.Printf("Throwing a Pokeball at %s... \n", name)

	pokemon, err := api.GetPokemonInfo(name)

	if err != nil {
		return err
	}

	chance := 1.0 / (1.0 + float32(pokemon.BaseExperience)*0.001)
	roll := rand.Float32()

	if roll < chance {
		fmt.Printf("%s was caught!\n", name)
		cachedPokemons[name] = pokemon
	} else {
		fmt.Printf("%s escaped\n!", name)
	}

	return nil
}

func commandInspect(config *config.ConfigStruct, name string) error {
	pokemon, ok := cachedPokemons[name]
	if !ok {
		return fmt.Errorf("No pokemon catched called %s", name)
	}

	fmt.Printf("Name: %s\n", pokemon.Name)
	fmt.Printf("Height: %v\n", pokemon.Height)
	fmt.Printf("Weight: %v\n", pokemon.Weight)
	fmt.Println("Stats:")

	for _, stat := range pokemon.Stats {
		fmt.Printf("  -%s: %v\n", stat.Stat.Name, stat.BaseStat)
	}
	fmt.Println("Types:")
	for _, pokemonType := range pokemon.Types {
		fmt.Printf("  -%s\n", pokemonType.Type.Name)
	}
	return nil
}

func commandPokdeox(config *config.ConfigStruct, name string) error {

	for key := range cachedPokemons {
		fmt.Printf("%s\n", key)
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
	"map": {
		Name:        "map",
		Description: commandNameAndDescription["map"],
		CallBackFn:  commandMap,
	},
	"mapb": {
		Name:        "mapb",
		Description: commandNameAndDescription["mapb"],
		CallBackFn:  commandMapB,
	},
	"explore": {
		Name:        "explore",
		Description: commandNameAndDescription["explore"],
		CallBackFn:  commandExplore,
	},
	"catch": {
		Name:        "catch",
		Description: commandNameAndDescription["catch"],
		CallBackFn:  commandCatch,
	},
	"inspect": {
		Name:        "inspect",
		Description: commandNameAndDescription["inspect"],
		CallBackFn:  commandInspect,
	},
	"pokdeox": {
		Name:        "pokdeox",
		Description: commandNameAndDescription["pokdeox"],
		CallBackFn:  commandPokdeox,
	},
}
