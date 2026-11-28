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

		smalletSide := min(l*w, w*h, h*l)
		s := 2*l*w + 2*w*h + 2*h*l

		paperTotal += s + smalletSide
	}

	log.Printf("Day1: %d", paperTotal)

}
