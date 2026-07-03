package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/rvanhoepen/pokecli/internal/pokecache"
	"github.com/rvanhoepen/pokecli/internal/pokedex"
)

type Client struct {
	cache   *pokecache.Cache
	baseUrl string
	client  *http.Client
}

type LocationAreaListResponse struct {
	Count    int    `json:"count"`
	Next     string `json:"next"`
	Previous string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

type LocationAreaDetailResponse struct {
	ID                int    `json:"id"`
	Name              string `json:"name"`
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

func NewClient(cacheInterval time.Duration) *Client {
	return &Client{
		cache:   pokecache.NewCache(cacheInterval),
		client:  &http.Client{},
		baseUrl: "https://pokeapi.co/api/v2/",
	}
}

func (c *Client) GetLocations(page int) ([]string, error) {
	fullUrl := c.baseUrl + "location-area/?offset=" + strconv.Itoa((page-1)*20) + "&limit=20"

	cached, ok := c.cache.Get(fullUrl)
	if ok {
		var response LocationAreaListResponse
		if err := json.Unmarshal(cached, &response); err != nil {
			return nil, err
		}
		return parseListOutput(response), nil
	}

	res, err := c.client.Get(fullUrl)
	if err != nil {
		return []string{}, err
	}

	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return []string{}, err
	}

	c.cache.Add(fullUrl, body)

	var response LocationAreaListResponse

	if err := json.Unmarshal(body, &response); err != nil {
		return []string{}, err
	}

	return parseListOutput(response), nil
}

func (c *Client) GetPokemonInArea(area string) ([]string, error) {
	fullUrl := c.baseUrl + "location-area/" + area + "/"

	cached, ok := c.cache.Get(fullUrl)
	if ok {
		var response LocationAreaDetailResponse
		if err := json.Unmarshal(cached, &response); err != nil {
			return nil, err
		}
		return parseDetailOutput(response), nil
	}

	res, err := c.client.Get(fullUrl)
	if err != nil {
		return []string{}, err
	}

	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return []string{}, err
	}

	c.cache.Add(fullUrl, body)

	var response LocationAreaDetailResponse

	if err := json.Unmarshal(body, &response); err != nil {
		return []string{}, err
	}

	return parseDetailOutput(response), nil
}

func (c *Client) GetPokemon(name string) (pokedex.Pokemon, error) {
	fullUrl := c.baseUrl + "pokemon/" + name + "/"

	cached, ok := c.cache.Get(fullUrl)
	if ok {
		var pokemon pokedex.Pokemon
		if err := json.Unmarshal(cached, &pokemon); err != nil {
			return pokedex.Pokemon{}, err
		}
		return pokemon, nil
	}

	res, err := c.client.Get(fullUrl)
	if err != nil {
		return pokedex.Pokemon{}, err
	}

	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return pokedex.Pokemon{}, err
	}

	c.cache.Add(fullUrl, body)

	var pokemon pokedex.Pokemon

	if err := json.Unmarshal(body, &pokemon); err != nil {
		return pokedex.Pokemon{}, err
	}

	return pokemon, nil
}

func parseListOutput(response LocationAreaListResponse) []string {
	names := []string{}

	for _, location := range response.Results {
		names = append(names, location.Name)
	}

	return names
}

func parseDetailOutput(response LocationAreaDetailResponse) []string {
	names := []string{}

	for _, encounters := range response.PokemonEncounters {
		names = append(names, encounters.Pokemon.Name)
	}

	return names
}
