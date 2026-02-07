package api

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	pokecache "araj.com/pokdeoxcli/internal"
)

type PokemomMapResponse struct {
	Count    int    `json:"count"`
	Next     string `json:"next"`
	Previous string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

type pokemonEncounterInLocationArea struct {
	EncounterMethodRates []struct {
		EncounterMethod struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"encounter_method"`
		VersionDetails []struct {
			Rate    int `json:"rate"`
			Version struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version"`
		} `json:"version_details"`
	} `json:"encounter_method_rates"`
	GameIndex int `json:"game_index"`
	ID        int `json:"id"`
	Location  struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"location"`
	Name  string `json:"name"`
	Names []struct {
		Language struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"language"`
		Name string `json:"name"`
	} `json:"names"`
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
		VersionDetails []struct {
			EncounterDetails []struct {
				Chance          int   `json:"chance"`
				ConditionValues []any `json:"condition_values"`
				MaxLevel        int   `json:"max_level"`
				Method          struct {
					Name string `json:"name"`
					URL  string `json:"url"`
				} `json:"method"`
				MinLevel int `json:"min_level"`
			} `json:"encounter_details"`
			MaxChance int `json:"max_chance"`
			Version   struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version"`
		} `json:"version_details"`
	} `json:"pokemon_encounters"`
}

var apiCache = pokecache.NewCache(1 * time.Minute)

func GetPokemonLocations(url string) (PokemomMapResponse, error) {
	urlToRequest := "https://pokeapi.co/api/v2/location-area"

	var payload PokemomMapResponse

	if len(url) > 0 {
		urlToRequest = url
	}

	if value, ok := apiCache.Get(urlToRequest); ok {

		buf := bytes.NewReader(value)
		err := binary.Read(buf, binary.LittleEndian, &payload)
		if err == nil {
			return payload, nil
		}
	}

	req, err := http.NewRequest("GET", urlToRequest, nil)
	if err != nil {
		return PokemomMapResponse{}, err
	}

	client := &http.Client{}
	res, err := client.Do(req)
	if err != nil {
		return PokemomMapResponse{}, err
	}

	defer res.Body.Close()

	decoder := json.NewDecoder(res.Body)

	if err := decoder.Decode(&payload); err != nil {
		return PokemomMapResponse{}, err
	}

	data, err := json.Marshal(payload)

	if err != nil {
		return PokemomMapResponse{}, err
	}

	apiCache.Add(urlToRequest, data)

	return payload, nil
}

func GetPokemonLocation(locationName string) (pokemonEncounterInLocationArea, error) {
	urlToRequest := fmt.Sprintf("https://pokeapi.co/api/v2/location-area/%s/", locationName)
	var payload pokemonEncounterInLocationArea

	if value, ok := apiCache.Get(urlToRequest); ok {

		buf := bytes.NewReader(value)
		err := binary.Read(buf, binary.LittleEndian, &payload)
		if err == nil {
			return payload, nil
		}
	}

	req, err := http.NewRequest("GET", urlToRequest, nil)
	if err != nil {
		return pokemonEncounterInLocationArea{}, err
	}

	client := &http.Client{}
	res, err := client.Do(req)
	if err != nil {
		return pokemonEncounterInLocationArea{}, err
	}

	defer res.Body.Close()

	decoder := json.NewDecoder(res.Body)

	if err := decoder.Decode(&payload); err != nil {
		return pokemonEncounterInLocationArea{}, err
	}

	data, err := json.Marshal(payload)

	if err != nil {
		return pokemonEncounterInLocationArea{}, err
	}

	apiCache.Add(urlToRequest, data)

	return payload, nil

}
