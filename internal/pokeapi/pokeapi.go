package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/rvanhoepen/pokedex/internal/pokecache"
)

type Client struct {
	cache *pokecache.Cache
}

type LocationAreaResponse struct {
	Count    int    `json:"count"`
	Next     string `json:"next"`
	Previous string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

func NewClient(cacheInterval time.Duration) *Client {
	return &Client{
		cache: pokecache.NewCache(cacheInterval),
	}
}

func (c *Client) GetLocations(page int) ([]string, error) {
	fullUrl := "https://pokeapi.co/api/v2/location-area/?offset=" + strconv.Itoa((page-1)*20) + "&limit=20"

	cached, ok := c.cache.Get(fullUrl)
	if ok {
		var locationAreaResponse LocationAreaResponse
		if err := json.Unmarshal(cached, &locationAreaResponse); err != nil {
			return nil, err
		}
		return parseOutput(locationAreaResponse), nil
	}

	res, err := http.Get(fullUrl)
	if err != nil {
		return []string{}, err
	}

	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	c.cache.Add(fullUrl, body)

	var locationAreaResponse LocationAreaResponse

	if err := json.Unmarshal(body, &locationAreaResponse); err != nil {
		return nil, err
	}

	return parseOutput(locationAreaResponse), nil
}

func parseOutput(locationAreaResponse LocationAreaResponse) []string {
	names := []string{}

	for _, location := range locationAreaResponse.Results {
		names = append(names, location.Name)
	}

	return names
}
