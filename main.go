package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/rvanhoepen/pokedex/internal/pokeapi"
	"github.com/rvanhoepen/pokedex/internal/pokedex"
)

type App struct {
	input       io.Reader
	output      io.Writer
	commands    map[string]cliCommand
	currentPage int
	api         *pokeapi.Client
	pokedex     *pokedex.Pokedex
}

type cliCommand struct {
	name        string
	description string
	callback    func(app *App, args []string) error
}

var errExit = errors.New("exit")

func main() {
	app := NewApp(os.Stdin, os.Stdout)
	app.run()
}

func NewApp(input io.Reader, output io.Writer) *App {
	app := &App{
		input:       input,
		output:      output,
		currentPage: 1,
		api:         pokeapi.NewClient(5 * time.Minute),
		pokedex:     pokedex.New(),
	}

	app.commands = map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Next list of areas",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Previous list of areas",
			callback:    commandMapBack,
		},
		"explore": {
			name:        "explore",
			description: "Find Pokemon in a region",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Try catching a Pokemon in the wild",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Inspect a caught Pokemon",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "List out Pokemon in Pokedex",
			callback:    commandPokedex,
		},
	}

	return app
}

func (app *App) run() {
	scanner := bufio.NewScanner(app.input)

	for {
		fmt.Fprint(app.output, "Pokedex > ")

		if !scanner.Scan() {
			return
		}

		parsedInput := cleanInput(scanner.Text())
		if len(parsedInput) == 0 {
			continue
		}

		commandName := parsedInput[0]
		args := parsedInput[1:]

		command, ok := app.commands[commandName]
		if !ok {
			// fmt.Fprintf(app.output, "Unknown command: %s\n", commandName)
			fmt.Fprintf(app.output, "Unknown command\n")
			continue
		}

		err := command.callback(app, args)
		if err == errExit {
			return
		}
		if err != nil {
			fmt.Fprintln(app.output, err)
		}
	}
}

func commandExit(app *App, _ []string) error {
	fmt.Fprintln(app.output, "Closing the Pokedex... Goodbye!")
	return errExit
}

func commandHelp(app *App, _ []string) error {
	fmt.Fprintln(app.output, "Welcome to the Pokedex!")
	fmt.Fprintln(app.output, "Usage")
	fmt.Fprintln(app.output)

	for _, v := range app.commands {
		fmt.Fprintf(app.output, "%s: %s\n", v.name, v.description)
	}
	return nil
}

func commandMap(app *App, _ []string) error {
	locations, err := app.api.GetLocations(app.currentPage)
	if err != nil {
		return err
	}

	for _, location := range locations {
		fmt.Fprintln(app.output, location)
	}

	app.currentPage++
	return nil
}

func commandMapBack(app *App, _ []string) error {
	previousPage := app.currentPage - 2
	if previousPage < 1 {
		fmt.Fprintln(app.output, "you're on the first page")
		return nil
	}

	locations, err := app.api.GetLocations(previousPage)
	if err != nil {
		return err
	}

	for _, location := range locations {
		fmt.Fprintln(app.output, location)
	}

	app.currentPage = previousPage + 1
	return nil
}

func commandExplore(app *App, args []string) error {
	if len(args) == 0 {
		return errors.New("you must provide an area name")
	}

	area := args[0]

	pokemon, err := app.api.GetPokemonInArea(area)
	if err != nil {
		return err
	}

	fmt.Fprintf(app.output, "Exploring %s...\n", area)
	fmt.Fprintln(app.output, "Found Pokemon:")

	for _, pokemon := range pokemon {
		fmt.Fprintf(app.output, " - %s\n", pokemon)
	}

	return nil
}

func commandCatch(app *App, args []string) error {
	if len(args) == 0 {
		return errors.New("you must provide a pokemon name")
	}

	name := args[0]

	fmt.Fprintf(app.output, "Throwing a Pokeball at %s...\n", name)

	pokemon, err := app.api.GetPokemon(name)
	if err != nil {
		return err
	}
	caught := app.pokedex.Catch(pokemon)

	if caught {
		fmt.Fprintf(app.output, "%s was caught!\n", pokemon.Name)
		fmt.Fprint(app.output, "You may now inspect it with the inspect command.\n")
	} else {
		fmt.Fprintf(app.output, "%s escaped!\n", pokemon.Name)
	}

	return nil
}

func commandInspect(app *App, args []string) error {
	if len(args) == 0 {
		return errors.New("you must provide a pokemon name")
	}

	name := args[0]

	pokemon, ok := app.pokedex.Get(name)
	if !ok {
		fmt.Fprintf(app.output, "you have not caught that pokemon\n")
		return nil
	}

	fmt.Fprintf(app.output, "%s", pokemon)
	return nil
}

func commandPokedex(app *App, _ []string) error {
	list := app.pokedex.ListNames()
	if len(list) == 0 {
		fmt.Fprintf(app.output, "oops, no Pokemon yet!\n")
		return nil
	}
	fmt.Fprint(app.output, "Your Pokedex:\n")
	for _, pokemon := range list {
		fmt.Fprintf(app.output, " - %s\n", pokemon)
	}
	return nil
}
