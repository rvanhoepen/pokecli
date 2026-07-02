package pokedex

import "math/rand"

type Pokemon struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	BaseExperience int    `json:"base_experience"`
}

type Pokedex struct {
	pokemon map[string]Pokemon
}

func (p *Pokedex) Add(pokemon Pokemon) {
	p.pokemon[pokemon.Name] = pokemon
}

func (p *Pokedex) Remove(pokemon Pokemon) {
	delete(p.pokemon, pokemon.Name)
}

func (p *Pokedex) Catch(pokemon Pokemon) bool {
	return pokemon.BaseExperience <= 0 || rand.Intn(pokemon.BaseExperience) < 50
}
