package api

import (
	"encoding/json"
	"net/http"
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

func GetPokemonLocations(url string) (PokemomMapResponse, error) {
	urlToRequest := "https://pokeapi.co/api/v2/location-area"

	if len(url) > 0 {
		urlToRequest = url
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

	var payload PokemomMapResponse
	decoder := json.NewDecoder(res.Body)

	if err := decoder.Decode(&payload); err != nil {
		return PokemomMapResponse{}, err
	}

	return payload, nil
}

func getPokemonLocation(locationName string) error {
	// urlToRequest := fmt.Sprintf("https://pokeapi.co/api/v2/location-area/%s/", locationName)

	return nil
}
