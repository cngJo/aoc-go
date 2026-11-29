package main

import "testing"

func Test_ContainsDuplicateChars(t *testing.T) {
	tests := []struct {
		input string
		exp   bool
	}{
		{"aa", true},
		{"aeiou", false},
		{"aabcdef", true},
		{"abcdeff", true},
		{"", false},
		{"a", false},
	}

	for _, tt := range tests {
		actual := containsDuplicateChars([]byte(tt.input))
		if actual != tt.exp {
			t.Fatalf("%s: expected %t, got %t", tt.input, tt.exp, actual)
		}
	}
}
