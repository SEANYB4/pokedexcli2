package main

import (
	"testing"
)

func TestCleanInput(t * testing.T) {

	cases := []struct {
			input string
			expected []string
		}{
		{
			input: "hello world",
			expected: []string{"hello", "world"},
		},
		{
			input: "Hi TheRe",
			expected: []string{"hi", "there"},
		},
	}

	for _, c := range cases {

		actual := cleanInput(c.input)

		if len(actual) != len(c.expected) {
			t.Errorf("Error: length of actual and expected don't match")
		}

		for i := range actual {

			word := actual[i]
			expectedWord := c.expected[i]

			if word != expectedWord {
				t.Errorf("Error: actual word doesn't match expected word")
			}
		}
	}
}
