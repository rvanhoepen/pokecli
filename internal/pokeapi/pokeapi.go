package pokeapi

import (
	"encoding/json"
	"net/http"
	"strconv"
)

type LocationAreaResponse struct {
	Count    int    `json:"count"`
	Next     string `json:"next"`
	Previous string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

func GetLocations(page int) ([]string, error) {
	fullUrl := "https://pokeapi.co/api/v2/location-area/?offset=" + strconv.Itoa((page-1)*20) + "&limit=20"

	res, err := http.Get(fullUrl)
	if err != nil {
		return []string{}, err
	}

	defer res.Body.Close()

	var locationAreaResponse LocationAreaResponse

	decoder := json.NewDecoder(res.Body)
	if err := decoder.Decode(&locationAreaResponse); err != nil {
		return []string{}, err
	}

	names := []string{}

	for _, location := range locationAreaResponse.Results {
		names = append(names, location.Name)
	}

	return names, nil
}
