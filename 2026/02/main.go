package main

import (
	"log"
	"os"
	"strings"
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

// distance from prev->end + distance to next
func calculateDistance(a, b byte) int {
	diff := len(pattern) - pattern[a] + pattern[b]

	// edge-case same position
	if diff == 0 {
		return 6
	}

	// "edge"-case for when we don't roll over
	// e.g. from o(2) to b(5) would be 6 - 2 + 5 = 9
	if diff > 6 {
		return diff - 6
	}

	return diff
}

func day2(program []byte) int {
	nSteps := make(map[byte]int)
	steps := make([]byte, 0)
	prev := byte('r')

	// Count each steps
	for _, step := range program {
		nSteps[step]++
	}

	for step := range nSteps {
		steps = append(steps, step)
	}

	newProg := ""
	for range steps {
		// calculate the furthest (available) step
		var furthestStep byte
		furthestDistance := 0
		for step := range nSteps {
			distance := calculateDistance(prev, step)
			if distance > furthestDistance {
				furthestDistance = distance
				furthestStep = step
			}
		}

		// append the block of furthest away steps to the new program
		newProg = newProg + strings.Repeat(string(furthestStep), nSteps[furthestStep])

		// remove step from nStep
		delete(nSteps, furthestStep)
		prev = furthestStep
	}

	// Solve the rearanged program with the logic from day1
	return day1([]byte(newProg))
}

func day1(program []byte) int {
	d := 0
	prev := byte('r')

	for _, next := range program {
		// distance from prev->end + distance to next
		d += calculateDistance(prev, next)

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
	log.Printf("Day2: %d", day2(b))
}
