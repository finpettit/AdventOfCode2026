package main

import (
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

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

func main() {
	seed, start, length := getParametersFromFile("data")
	end := start - 1 + length

	fmt.Println(extendSeed(seed, end)[start-1 : end])
}
