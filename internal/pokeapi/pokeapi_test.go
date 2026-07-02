package pokeapi

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"
)

const locationAreaResponseJSON = `{
	"count": 2,
	"next": "https://pokeapi.co/api/v2/location-area/?offset=20&limit=20",
	"previous": "",
	"results": [
		{
			"name": "canalave-city-area",
			"url": "https://pokeapi.co/api/v2/location-area/1/"
		},
		{
			"name": "eterna-city-area",
			"url": "https://pokeapi.co/api/v2/location-area/2/"
		}
	]
}`

func TestGetLocations(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(locationAreaResponseJSON))
	}))
	defer server.Close()

	client := NewClient(time.Minute)
	client.baseUrl = server.URL + "/"

	names, err := client.GetLocations(1)
	if err != nil {
		t.Fatal(err)
	}

	want := []string{"canalave-city-area", "eterna-city-area"}
	if !slices.Equal(names, want) {
		t.Fatalf("got %v, want %v", names, want)
	}
}
