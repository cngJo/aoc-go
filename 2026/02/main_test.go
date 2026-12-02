package main

import "testing"

func Test_Abs(t *testing.T) {
	tests := []struct {
		value int
		abs   int
	}{
		{0, 0},
		{1, 1},
		{-1, 1},
	}

	for _, tt := range tests {
		actual := abs(tt.value)
		if actual != tt.abs {
			t.Fatalf("abs(%d) expected to be %d but got %d", tt.value, tt.abs, actual)
		}
	}

}

func Test_Day1(t *testing.T) {
	tests := []struct {
		prog string
		exp  int
	}{
		{"o", 1},
		{"ob", 4},
		{"obb", 10},
		{"obbv", 11},
		{"obbvb", 16},
		{"roygbv", 11},
		{"vbgyor", 30},
		{"vvvvvv", 35},
	}

	for _, tt := range tests {
		actual := day1([]byte(tt.prog))
		if actual != tt.exp {
			t.Fatalf("Programm %s expected to travel a distance of %d but got %d.", tt.prog, tt.exp, actual)
		}
	}
}

func Test_Day2(t *testing.T) {
	tests := []struct {
		prog string
		exp  int
	}{
		{"vrvbvg", 33},
		{"groovyyoyo", 55},
		{"roygbvroygbvroygbv", 103},
	}

	for _, tt := range tests {
		actual := day2([]byte(tt.prog))
		if actual != tt.exp {
			t.Fatalf("Programm %s expected to travel a distance of %d but got %d.", tt.prog, tt.exp, actual)
		}
	}
}