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

func day2(input []byte) int {
	grid := make(map[string]int)

	xS := 0
	yS := 0

	xR := 0
	yR := 0

	robot := false

	// Lock in the starting position
	grid[fmt.Sprintf("%d,%d", xS, yS)] += 1
	grid[fmt.Sprintf("%d,%d", xR, yR)] += 1

	for _, ins := range input {
		switch ins {
		case '>':
			if robot {
				xR++
			} else {
				xS++
			}

		case '<':
			if robot {
				xR--
			} else {
				xS--
			}

		case '^':
			if robot {
				yR++
			} else {
				yS++
			}

		case 'v':
			if robot {
				yR--
			} else {
				yS--
			}

		default:
			log.Printf("error: unexpected input: %s", string(ins))
		}

		// update the coordinate in the grid
		if robot {
			grid[fmt.Sprintf("%d,%d", xR, yR)] += 1
		} else {
			grid[fmt.Sprintf("%d,%d", xS, yS)] += 1
		}

		// Toogle between Santa and Robo-Santa
		robot = !robot
	}

	return len(grid)
}

func main() {
	b, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatalln("error: you need to create input.txt")
	}

	log.Printf("Day1: %d", day1(b))
	log.Printf("Day2: %d", day2(b))
}

func day1(input []byte) int {
	grid := make(map[string]int)

	x := 0
	y := 0

	// Lock in the starting position
	grid[fmt.Sprintf("%d,%d", x, y)] += 1

	for _, ins := range input {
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

	return len(grid)
}
