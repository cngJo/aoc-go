package main

import (
	"log"
	"os"
	"regexp"
	"strings"
)

var vovelRegexp = regexp.MustCompile("[aeiou]")
var forbiddenRegexp = regexp.MustCompile("(ab|cd|pq|xy)")

func containsDuplicateChars(b []byte) bool {
	m := len(b)
	for i, c := range b {
		if i+1 == m {
			return false
		}
		if c == b[i+1] {
			return true
		}
	}
	return false
}

func isNice(b []byte) bool {
	// It needs to contain at lest three vovels
	if len(vovelRegexp.FindAll(b, 3)) < 3 {
		return false
	}

	// It needs to contain at lest one character twice in a row
	if !containsDuplicateChars(b) {
		return false
	}

	// It need to NOT contain any of the forbidden sequences
	if forbiddenRegexp.Match(b) {
		return false
	}

	return true
}

func main() {
	b, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatalln("error: you need to create input.txt")
	}

	lines := strings.Split(string(b), "\n")

	log.Printf("Day1: %d", day1(lines))
}

func day1(input []string) int {

	running := 0

	for _, s := range input {
		if isNice([]byte(s)) {
			running++
		}
	}

	return running
}
