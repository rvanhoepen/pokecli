package main

import (
	"strings"
	"testing"
)

func TestExitCommand(t *testing.T) {
	input := strings.NewReader("exit\n")
	var output strings.Builder

	app := NewApp(input, &output)

	called := false
	app.commands["exit"] = cliCommand{
		name:        "exit",
		description: "Exit the Pokedex",
		callback: func(app *App, _ []string) error {
			called = true
			return nil
		},
	}

	app.run()

	if !called {
		t.Errorf("expected 'exit' callback to be called on 'exit'")
	}
}

func TestEmptyInputDoesNotPanic(t *testing.T) {
	input := strings.NewReader("\n")
	var output strings.Builder

	app := NewApp(input, &output)

	app.run()
}

func TestHelpInput(t *testing.T) {
	input := strings.NewReader("help\n")
	var output strings.Builder

	app := NewApp(input, &output)

	called := false
	app.commands["help"] = cliCommand{
		name:        "help",
		description: "Displays a help message",
		callback: func(app *App, _ []string) error {
			called = true
			return nil
		},
	}

	app.run()

	if !called {
		t.Errorf("expected 'help' callback to be called on 'help'")
	}
}

func TestCanInputTwoDifferentCommands(t *testing.T) {
	input := strings.NewReader("help\nexit\n")
	var output strings.Builder

	app := NewApp(input, &output)
	app.run()

	got := output.String()

	if !strings.Contains(got, "Welcome to the Pokedex!") {
		t.Errorf("expected help output")
	}

	if !strings.Contains(got, "Closing the Pokedex") {
		t.Errorf("expected exit output")
	}
}
