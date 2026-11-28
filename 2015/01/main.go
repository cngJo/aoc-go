package main

import (
	"log"
	"os"
)

func main() {
	b, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatalln("error: you need to create input.txt")
	}

	floor := 0
	firstBasement := 0
	for i, ins := range b {
		switch ins {
		case '(':
			floor++
		case ')':
			floor--
		}
		if floor < 0 && firstBasement == 0 {
			firstBasement = i + 1
		}
	}

	log.Printf("Day1: %d", floor)
	log.Printf("Day2: %d", firstBasement)
}
