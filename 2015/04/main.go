package main

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"log"
	"os"
)

func main() {
	b, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatalln("error: you need to create input.txt")
	}

	base := string(b)
	sample := 1

	for {
		input := fmt.Sprintf("%s%d", base, sample)
		check := md5.Sum([]byte(input))

		enc := hex.EncodeToString(check[:])

		valid := true

		for i := 0; i < 5; i++ {
			if enc[i] != '0' {
				valid = false
			}
		}

		if valid {
			break
		}
		sample++
	}

	log.Printf("Day1: %d", sample)

}
