package main

import "testing"

func Test_ParseCoordinate(t *testing.T) {
	tests := []struct {
		coord  string
		result [2]int
	}{
		{"10,10", [2]int{10, 10}},
	}

	for _, tt := range tests {
		x, y := parseCoordinate(tt.coord)
		if tt.result[0] != x {
			t.Fatalf("coord=%s; unexpected x: %d", tt.coord, x)
		}
		if tt.result[1] != y {
			t.Fatalf("coord=%s; unexpected y: %d", tt.coord, y)
		}
	}
}

func Test_Day1(t *testing.T) {
	tests := []struct {
		name         string
		instructions []string
		exp          int
	}{
		{"first 1000 lights on", []string{"turn on 0,0 through 999,0"}, 1000},
		{"center 4 lights", []string{"toggle 499,499 through 500,500"}, 4},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := day1(tt.instructions)

			if actual != tt.exp {
				t.Fatalf("got=%d, exp=%d\n", actual, tt.exp)
			}
		})
	}
}

func Test_Day2(t *testing.T) {
	tests := []struct {
		name         string
		instructions []string
		exp          int
	}{
		{"turn on then toggle", []string{
			"turn on 0,0 through 999,0",
			"toggle 0,0 through 999,0",
		}, 3000},
		{"center 4 lights", []string{"toggle 499,499 through 500,500"}, 8},
		{"turn on one light", []string{"turn on 0,0 through 0,0"}, 1},
		{"toggle every light", []string{"toggle 0,0 through 999,999"}, 2_000_000},
		{"no negative light level", []string{
			"turn on 0,0 through 999,0",
			"turn off 0,0 through 999,0",
			"turn off 0,0 through 999,0",
		}, 0},
		{"turn on, toggle, and turn off", []string{
			"turn on 0,0 through 999,0",
			"toggle 0,0 through 999,0",
			"turn off 0,0 through 999,0",
		}, 2000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := day2(tt.instructions)

			if actual != tt.exp {
				t.Fatalf("got=%d, exp=%d\n", actual, tt.exp)
			}
		})
	}
}
