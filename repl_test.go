package main

import (
	"reflect"
	"testing"
)

func TestCleanInput(t *testing.T) {
	tests := map[string]struct {
		input    string
		expected []string
	}{

		"extra space": {
			input:    "   hello  world   ",
			expected: []string{"hello", "world"},
		},
		"capitals": {
			input:    "HELLO World",
			expected: []string{"hello", "world"},
		},
		"single world": {
			input:    "world",
			expected: []string{"world"},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			actual := cleanInput(test.input)
			if len(actual) != len(test.expected) {
				t.Fatalf("expected length: %v, got length: %v", len(test.expected), len(actual))
			}
			for i := range actual {
				got := actual[i]
				want := test.expected[i]
				if !reflect.DeepEqual(want, got) {
					t.Fatalf("expected: %#v, got: %#v", want, got)
				}
			}
		})
	}
}
