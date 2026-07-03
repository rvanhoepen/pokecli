package pokedex

import (
	"fmt"
	"math/rand"
)

type Pokemon struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	BaseExperience int    `json:"base_experience"`
	Height         int    `json:"height"`
	Weight         int    `json:"weight"`
	Stats          []struct {
		BaseStat int `json:"base_stat"`
		Stat     struct {
			Name string `json:"name"`
		} `json:"stat"`
	} `json:"stats"`
	Types []struct {
		Slot int `json:"slot"`
		Type struct {
			Name string `json:"name"`
		} `json:"type"`
	} `json:"types"`
}

type Pokedex struct {
	pokemon map[string]Pokemon
}

func New() *Pokedex {
	return &Pokedex{
		pokemon: make(map[string]Pokemon),
	}
}

func (p Pokemon) String() string {
	result := fmt.Sprintf("Name: %s\nHeight: %d\nWeight: %d\nStats:\n", p.Name, p.Height, p.Weight)
	for _, stat := range p.Stats {
		result = result + fmt.Sprintf("  -%s: %v\n", stat.Stat.Name, stat.BaseStat)
	}
	result = result + "Types:\n"
	for _, pType := range p.Types {
		result = result + fmt.Sprintf("  - %s\n", pType.Type.Name)
	}
	return result
}

func (p *Pokedex) Add(pokemon Pokemon) {
	p.pokemon[pokemon.Name] = pokemon
}

func (p *Pokedex) Remove(pokemon Pokemon) {
	delete(p.pokemon, pokemon.Name)
}

func (p *Pokedex) Catch(pokemon Pokemon) bool {
	caught := pokemon.BaseExperience <= 0 || rand.Intn(pokemon.BaseExperience) < 50
	if caught {
		p.Add(pokemon)
	}
	return caught
}

func (p *Pokedex) Get(name string) (Pokemon, bool) {
	pokemon, ok := p.pokemon[name]
	if !ok {
		return Pokemon{}, false
	}
	return pokemon, true
}

func (p *Pokedex) List() []Pokemon {
	result := make([]Pokemon, 0)

	for _, pokemon := range p.pokemon {
		result = append(result, pokemon)
	}

	return result
}

func (p *Pokedex) ListNames() []string {
	list := p.List()
	result := make([]string, len(list))

	for i, pokemon := range list {
		result[i] = pokemon.Name
	}

	return result
}
