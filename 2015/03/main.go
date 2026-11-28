package main

import (
	"fmt"
	"log"
	"os"
)

type Coord struct {
	X int
	Y int
}

func main() {
	b, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatalln("error: you need to create input.txt")
	}

	grid := make(map[string]int)

	x := 0
	y := 0

	// Lock in the starting position
	grid[fmt.Sprintf("%d,%d", x, y)] += 1

	for _, ins := range b {
		switch ins {
		case '>':
			x++
		case '<':
			x--
		case '^':
			y++
		case 'v':
			y--
		default:
			log.Printf("error: unexpected input: %s", string(ins))
		}

		// update the coordinate in the grid
		grid[fmt.Sprintf("%d,%d", x, y)] += 1
	}

	log.Printf("Day1: %d\n", len(grid))
}
