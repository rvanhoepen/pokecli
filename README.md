# Pokedex CLI

A command-line Pokemon exploration game written in Go. The app uses the [PokeAPI](https://pokeapi.co/) to list location areas, explore Pokemon encounters, catch Pokemon, and inspect the Pokemon you have added to your Pokedex.

## Features

- Interactive REPL-style CLI with a `Pokedex >` prompt
- Location-area browsing with forward and backward pagination
- Pokemon encounter lookup by location area
- Pokemon catching with randomized catch success
- Local in-memory Pokedex for caught Pokemon
- Pokemon inspection with height, weight, stats, and types
- In-memory API response cache with automatic cleanup

## Requirements

- Go 1.26.3 or newer
- Internet access for PokeAPI requests

## Getting Started

Run the app:

```sh
go run .
```

Or build and run the binary:

```sh
go build -o pokedex
./pokedex
```

Run tests:

```sh
go test ./...
```

## Commands

| Command | Description |
| --- | --- |
| `help` | Show available commands |
| `exit` | Exit the Pokedex |
| `map` | Show the next page of location areas |
| `mapb` | Show the previous page of location areas |
| `explore <area>` | List Pokemon found in a location area |
| `catch <pokemon>` | Try to catch a Pokemon |
| `inspect <pokemon>` | Inspect a caught Pokemon |
| `pokedex` | List caught Pokemon |

## Example Session

```text
Pokedex > map
canalave-city-area
eterna-city-area
pastoria-city-area
...

Pokedex > explore canalave-city-area
Exploring canalave-city-area...
Found Pokemon:
 - tentacool
 - tentacruel
 - staryu
 ...

Pokedex > catch tentacool
Throwing a Pokeball at tentacool...
tentacool was caught!
You may now inspect it with the inspect command.

Pokedex > inspect tentacool
Name: tentacool
Height: 9
Weight: 455
Stats:
  -hp: 40
  -attack: 40
  -defense: 35
Types:
  - water
  - poison
```

## Project Structure

```text
.
├── main.go                    # App setup, REPL loop, and CLI commands
├── repl.go                    # Input cleanup helpers
├── internal/
│   ├── pokeapi/               # PokeAPI client
│   ├── pokecache/             # In-memory cache for API responses
│   └── pokedex/               # Pokedex and Pokemon models
└── *_test.go                  # Unit tests
```

## Roadmap

- Update the CLI to support the up arrow for cycling through previous commands
- Simulate battles between Pokemon
- Add more unit tests
- Refactor code to improve organization and testability
- Keep Pokemon in a party and allow them to level up
- Allow caught Pokemon to evolve after a set amount of time
- Persist a user's Pokedex to disk so progress can be saved between sessions
- Use the PokeAPI to make exploration more interesting, such as presenting area choices instead of requiring typed area names
- Add random encounters with wild Pokemon
- Add support for different ball types, such as Pokeballs, Great Balls, and Ultra Balls, with different catch chances
