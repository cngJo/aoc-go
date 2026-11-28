package main

import (
	"log"
	"os"
	"strconv"
	"strings"
)

func main() {
	b, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatalln("error: you need to create input.txt")
	}

	rows := strings.Split(string(b), "\n")

	paperTotal := 0
	ribbonTotal := 0

	for _, r := range rows {
		p := strings.Split(r, "x")

		l, err := strconv.Atoi(p[0])
		if err != nil {
			log.Printf("error: cannot parse input. Unexpected %s for integer.", p[0])
		}

		w, err := strconv.Atoi(p[1])
		if err != nil {
			log.Printf("error: cannot parse input. Unexpected %s for integer.", p[1])
		}

		h, err := strconv.Atoi(p[2])
		if err != nil {
			log.Printf("error: cannot parse input. Unexpected %s for integer.", p[2])
		}

		surfaceMin := min(l*w, w*h, h*l)
		s := 2*l*w + 2*w*h + 2*h*l

		sideMax := max(l, w, h)
		sideTotal := l + w + h

		// the two shortest sides added up twice.
		shortestDistance := (sideTotal - sideMax) * 2
		volume := l * w * h

		ribbonTotal += volume + shortestDistance

		paperTotal += s + surfaceMin
	}

	log.Printf("Day1: %d", paperTotal)
	log.Printf("Day2: %d", ribbonTotal)
}
