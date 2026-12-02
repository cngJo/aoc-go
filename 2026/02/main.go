package main

import (
	"log"
	"os"
)

var pattern = map[byte]int{
	'r': 1,
	'o': 2,
	'y': 3,
	'g': 4,
	'b': 5,
	'v': 6,
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func day1(program []byte) int {
	d := 0
	prev := byte('r')
	end := len(pattern)

	for _, next := range program {
		// distance from prev->end + distance to next
		diff := end - pattern[prev] + pattern[next]

		// edge-case same position
		if diff == 0 {
			diff = 6
		}

		// "edge"-case for when we don't roll over
		// e.g. from o(2) to b(5) would be 6 - 2 + 5 = 9
		if diff > 6 {
			diff -= 6
		}

		d += diff

		prev = next
	}

	return d
}

func main() {
	b, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatalln("error: you need to create input.txt")
	}

	log.Printf("Day1: %d", day1(b))
}
