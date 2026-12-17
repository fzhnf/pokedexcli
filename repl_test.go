package main

import (
	"fmt"
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},

		{
			input:    "  jane  doe  ",
			expected: []string{"jane", "doe"},
		},
		// add more cases here
	}
	for _, c := range cases {
		actual := cleanInput(c.input)
		fmt.Println(actual)
		// Check the length of the actual slice
		// if they don't match, use t.Errorf and continue to the next case
		if len(actual) != len(c.expected) {

			t.Errorf("different length between actual:%d and expected:%d", len(actual), len(c.expected))
			continue
		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			// Check each word in the slice
			// if they don't match, use t.Errorf to print an error message
			// and fail the test
			if word != expectedWord {
				t.Errorf("unexpected result")
				continue
			}
		}
	}
}
