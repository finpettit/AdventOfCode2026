package main

import (
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

const extraStart = 100000000000000

func toNumber(text string) int {
	number, err := strconv.Atoi(text)
	if err != nil {
		log.Fatal(err)
	}

	return number
}

func getParametersFromFile(fileName string) (string, int, int) {
	data, err := os.ReadFile(fileName)
	if err != nil {
		log.Fatal(err)
	}

	var values []string
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		_, value, _ := strings.Cut(line, ": ")
		values = append(values, value)
	}

	return values[0], toNumber(values[1]), toNumber(values[2])
}

func extendSeed(seed string, length int) string {
	letters := []byte(seed)

	for step := 1; len(letters) < length; step++ {
		section := slices.Clone(letters[step-1 : step*2-1])
		slices.Reverse(section)
		letters = append(letters, section...)
	}

	return string(letters)
}

// Follow a letter back through each place it was copied from, until it is in the seed
func findLetter(seed string, position int) byte {
	for position >= len(seed) {
		step := 1
		length := len(seed)

		for length+step <= position {
			length += step
			step++
		}

		position = step*2 - 2 - (position - length)
	}

	return seed[position]
}

func getPassword(seed string, start, length int) string {
	var password []byte
	for index := range length {
		password = append(password, findLetter(seed, start-1+index))
	}

	return string(password)
}

func main() {
	seed, start, length := getParametersFromFile("data")
	end := start - 1 + length

	fmt.Println(extendSeed(seed, end)[start-1 : end])        // Task One
	fmt.Println(getPassword(seed, start+extraStart, length)) // Task Two
}
