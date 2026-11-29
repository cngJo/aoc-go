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

func Test_ContainsDuplicateCharsSeparatedByOne(t *testing.T) {
	tests := []struct {
		input string
		exp   bool
	}{
		{"aaa", true},
		{"xyx", true},
		{"abcdefeghi", true},
		{"aa", false},
		{"abababab", true},
		{"", false},
		{"a", false},
	}

	for _, tt := range tests {
		actual := containsDuplicateCharsSeparatedByOne([]byte(tt.input))
		if actual != tt.exp {
			t.Fatalf("%s: expected %t, got %t", tt.input, tt.exp, actual)
		}
	}
}

func Test_ContainsPairsOfTwoLetters(t *testing.T) {
	tests := []struct {
		input string
		exp   bool
	}{
		{"xyxy", true},
		{"aabcdefgaa", true},
		{"ieodomkazucvgmuy", false},
		{"aa", false},
		{"aaa", false},
		{"", false},
		{"a", false},
		// the tricky one ... two pair that don't overlap. 
		// 'cauz of this we need the continue to not update the position of already found pairs.
		{"aaaa", true},
	}

	for _, tt := range tests {
		actual := containsPairsOfTwoLetters([]byte(tt.input))
		if actual != tt.exp {
			t.Fatalf("%s: expected %t, got %t", tt.input, tt.exp, actual)
		}
	}
}

func Test_IsNiceDay2(t *testing.T) {
	tests := []struct {
		input string
		exp   bool
	}{
		{"qjhvhtzxzqqjkmpb", true},
		{"xxyxx", true},
		{"uurcxstgmygtbstg", false},
		{"ieodomkazucvgmuy", false},
	}

	for _, tt := range tests {
		actual := isNiceDay2([]byte(tt.input))
		if actual != tt.exp {
			t.Fatalf("%s: expected %t, got %t", tt.input, tt.exp, actual)
		}
	}
}

