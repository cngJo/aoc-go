package main

import (
	"log"
	"os"
	"sort"
	"strconv"
	"strings"
)

func solveDay(input []string, filter func([]int) []int) int {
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

	filtered := filter(keys)
	result := 1
	for _, id := range filtered {
		result *= id
	}

	return result
}

func day2(input []string) int {
	return solveDay(input, func(i []int) []int {
		return i[len(i)-3:]
	})
}

func day1(input []string) int {
	return solveDay(input, func(i []int) []int {
		return i[0:3]
	})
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
