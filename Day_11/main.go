package main

import (
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

const itemNumber = 2026

func getInstructionsFromFile(fileName string) [][]string {
	data, err := os.ReadFile(fileName)
	if err != nil {
		log.Fatal(err)
	}

	var instructions [][]string
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		instructions = append(instructions, strings.Fields(line))
	}

	return instructions
}

func toNumber(text string) int {
	number, err := strconv.Atoi(text)
	if err != nil {
		log.Fatal(err)
	}

	return number
}

func shouldRun(instruction []string, value int) bool {
	if !slices.Contains(instruction, "if") {
		return true
	}

	limit := toNumber(instruction[8])
	if instruction[7] == "<" {
		return value < limit
	}

	return value > limit
}

func runInstruction(instruction []string, value int) int {
	if !shouldRun(instruction, value) {
		return value
	}

	if instruction[3] == "+" {
		return value + toNumber(instruction[4])
	}

	return toNumber(instruction[2]) - value
}

func findLocation(instructions [][]string, item int) int {
	value := item
	for _, instruction := range instructions {
		value = runInstruction(instruction, value)
	}

	return value
}

func main() {
	instructions := getInstructionsFromFile("data")
	fmt.Println(findLocation(instructions, itemNumber))
}
