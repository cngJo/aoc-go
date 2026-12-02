package main

import (
	"log"
	"os"
	"sort"
	"strconv"
	"strings"
)

func day2(input []string) int {
	dict := make(map[int]int)

	for _, idS := range input {
		id, err := strconv.Atoi(idS)
		if err != nil {
			log.Fatalf("error: cannot parse %s as int: %e", idS, err)
		}

		dict[id]++
	}

	keys := make([]int, 0)
	for key := range dict {
		keys = append(keys, key)
	}

	sort.Slice(keys, func(i, j int) bool {
		return dict[keys[i]] > dict[keys[j]]
	})

	leastThree := keys[len(keys)-3:]
	result := 1
	for _, id := range leastThree {
		result *= id
	}

	return result
}

func day1(input []string) int {
	dict := make(map[int]int)

	for _, idS := range input {
		id, err := strconv.Atoi(idS)
		if err != nil {
			log.Fatalf("error: cannot parse %s as int: %e", idS, err)
		}

		dict[id]++
	}

	keys := make([]int, 0)
	for key := range dict {
		keys = append(keys, key)
	}

	sort.Slice(keys, func(i, j int) bool {
		return dict[keys[i]] > dict[keys[j]]
	})

	topThree := keys[0:3]
	result := 1
	for _, id := range topThree {
		result *= id
	}

	return result
}

func main() {
	b, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatalln("error: you need to create input.txt")
	}

	lines := strings.Split(string(b), "\n")

	log.Printf("Day1: %d", day1(lines))
	log.Printf("Day2: %d", day2(lines))
}
