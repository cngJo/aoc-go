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

// It contains a pair of any two letters that appears at least twice in the string without overlapping,
// like xyxy (xy) or aabcdefgaa (aa), but not like aaa (aa, but it overlaps).
func containsPairsOfTwoLetters(b []byte) bool {
	var found map[string]int = make(map[string]int)

	for i := 0; i < len(b)-1; i++ {
		pair := string(b[i]) + string(b[i+1])
		val, ok := found[pair]
		if ok {
			// ok == found in map
			if val <= i-2 {
				return true
			}
			continue
		}
		found[pair] = i
	}

	return false
}

// It contains at least one letter which repeats with exactly one letter between them, like xyx, abcdefeghi (efe), or even aaa.
func containsDuplicateCharsSeparatedByOne(b []byte) bool {
	m := len(b)
	for i, c := range b {
		if i+2 >= m {
			return false
		}
		if c == b[i+2] {
			return true
		}
	}
	return false
}

func isNiceDay1(b []byte) bool {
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

func isNiceDay2(b []byte) bool {
	if !containsPairsOfTwoLetters(b) {
		return false
	}

	if !containsDuplicateCharsSeparatedByOne(b) {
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
	log.Printf("Day2: %d", day2(lines))
}

func day1(input []string) int {

	running := 0

	for _, s := range input {
		if isNiceDay1([]byte(s)) {
			running++
		}
	}

	return running
}

func day2(input []string) int {

	running := 0

	for _, s := range input {
		if isNiceDay2([]byte(s)) {
			running++
		}
	}

	return running
}
