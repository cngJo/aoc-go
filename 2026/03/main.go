package main

import (
	"bytes"
	"log"
	"os"
)

func checkForSquare(grid [][]byte, r, c, length int) bool {
	// bottom/right bound check.
	if len(grid) <= r+length || len(grid[r]) <= c+length{
		return false
	}

	return grid[r][c] == '#' && // top left
		grid[r+length][c] == '#' && // top right
		grid[r][c+length] == '#' && // bottom left
		grid[r+length][c+length] == '#' // bottom right
}

func findSquaresFromPosition(grid [][]byte, startRow, startCol int) int {
	var found int = 0
	var potentialSquareLenghts []int

	// find all the trees to the right in the same row
	for col := startCol + 1; col < len(grid[startRow]); col++ {
		char := grid[startRow][col]
		len := col - startCol

		if char == '#' {
			// ... and note the distances
			potentialSquareLenghts = append(potentialSquareLenghts, len)
		}
	}

	// check for each distance if a square exists
	for _, l := range potentialSquareLenghts {
		if checkForSquare(grid, startRow, startCol, l) {
			found++
		}
	}

	return found
}

func day1(grid [][]byte) int {
	var found int

	// Loop every row and col

	for r := 0; r < len(grid)-1; r++ {
		for c := 0; c < len(grid[r])-1; c++ {
			char := grid[r][c]

			switch char {
			case '.':
				continue
			case '#':
				found += findSquaresFromPosition(grid, r, c)
			default:
				log.Fatalf("error: invalid char %c in grid!", char)
			}
		}
	}

	return found
}

func main() {
	b, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatalln("error: you need to create input.txt")
	}

	grid := bytes.Split(b, []byte("\n"))

	log.Printf("Day1: %d", day1(grid))
}
