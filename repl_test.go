package main

import (
	"slices"
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    " this that  ",
			expected: []string{"this", "that"},
		},
		{
			input:    "this    that",
			expected: []string{"this", "that"},
		},
		{
			input:    "this that   ",
			expected: []string{"this", "that"},
		},
		{
			input:    "   this that",
			expected: []string{"this", "that"},
		},
		{
			input:    "this that",
			expected: []string{"this", "that"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)

		if !slices.Equal(actual, c.expected) {
			t.Errorf("cleanInput(%q) = %v, expected %v", c.input, actual, c.expected)
		}
	}
}
