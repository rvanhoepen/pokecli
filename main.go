package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/rvanhoepen/pokedex/internal/pokeapi"
)

type App struct {
	input       io.Reader
	output      io.Writer
	commands    map[string]cliCommand
	currentPage int
	api         *pokeapi.Client
}

type cliCommand struct {
	name        string
	description string
	callback    func(app *App) error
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

		command, ok := app.commands[commandName]
		if !ok {
			// fmt.Fprintf(app.output, "Unknown command: %s\n", commandName)
			fmt.Fprintf(app.output, "Unknown command")
			continue
		}

		err := command.callback(app)
		if err == errExit {
			return
		}
		if err != nil {
			fmt.Fprintln(app.output, err)
		}
	}
}

func commandExit(app *App) error {
	fmt.Fprintln(app.output, "Closing the Pokedex... Goodbye!")
	return errExit
}

func commandHelp(app *App) error {
	fmt.Fprintln(app.output, "Welcome to the Pokedex!")
	fmt.Fprintln(app.output, "Usage")
	fmt.Fprintln(app.output)

	for _, v := range app.commands {
		fmt.Fprintf(app.output, "%s: %s\n", v.name, v.description)
	}
	return nil
}

func commandMap(app *App) error {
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

func commandMapBack(app *App) error {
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
