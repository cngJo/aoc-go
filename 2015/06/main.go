package main

import (
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"
)

var lineRegexp = regexp.MustCompile(`([a-z\s]+)(\d+,\d+)([a-z\s]+)(\d+,\d+)`)

func parseCoordinate(s string) (int, int) {
	p := strings.Split(s, ",")
	x, err := strconv.Atoi(p[0])
	if err != nil {
		log.Fatalf("error: cannot parse coordinate: %s.", s)
	}

	y, err := strconv.Atoi(p[1])
	if err != nil {
		log.Fatalf("error: cannot parse coordinate: %s.", s)
	}

	return x, y
}

func day1(rows []string) int {
	var grid = make(map[[2]int]bool)

	for _, row := range rows {
		parts := lineRegexp.FindAllStringSubmatch(row, -1)[0]
		if len(parts) != 5 {
			log.Fatalf("error: cannot parse line: %s\n", row)
		}

		instruction := strings.TrimSpace(parts[1])
		c1 := parts[2]
		c2 := parts[4]

		x1, y1 := parseCoordinate(c1)
		x2, y2 := parseCoordinate(c2)

		for x := x1; x <= x2; x++ {
			for y := y1; y <= y2; y++ {
				switch instruction {
				case "turn on":
					grid[[2]int{x, y}] = true
				case "turn off":
					grid[[2]int{x, y}] = false
				case "toggle":
					grid[[2]int{x, y}] = !grid[[2]int{x, y}]
				default:
					log.Fatalf("error: invalid instruction %s", instruction)
				}
			}
		}
	}

	activeLights := 0
	for _, light := range grid {
		if light {
			activeLights++
		}
	}

	return activeLights
}

func main() {
	b, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatalln("error: you need to create input.txt")
	}

	lines := strings.Split(string(b), "\n")

	log.Printf("Day1: %d", day1(lines))
}
