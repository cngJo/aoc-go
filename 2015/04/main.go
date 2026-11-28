package main

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	b, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatalln("error: you need to create input.txt")
	}

	log.Printf("Day1: %d", day1(b))
	log.Printf("Day2: %d", day2(b))
}

func day1(input []byte) int {
	return solveForZeroDigits(input, 5)
}

func day2(input []byte) int {
	return solveForZeroDigits(input, 6)
}

func solveForZeroDigits(input []byte, n int) int {
	base := string(input)
	sample := 1
	prefix := strings.Repeat("0", n)

	for {
		input := fmt.Sprintf("%s%d", base, sample)
		check := md5.Sum([]byte(input))

		enc := hex.EncodeToString(check[:])

		if strings.HasPrefix(enc, prefix) {
			break
		}

		sample++
	}

	return sample
}
