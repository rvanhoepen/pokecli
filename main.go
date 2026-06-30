package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
)

type App struct {
	input    io.Reader
	output   io.Writer
	commands map[string]cliCommand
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
		input:  input,
		output: output,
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
	}

	return app
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{}
}

func (app *App) run() {
	scanner := bufio.NewScanner(app.input)

	for {
		fmt.Print("Pokedex > ")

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
