package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

const target = "SHOVEL"

type Point struct {
	X int
	Y int
}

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

func toPoint(text string) Point {
	x, y, _ := strings.Cut(text, ",")
	return Point{X: toNumber(x), Y: toNumber(y)}
}

// Returns false if the instruction relies on a location that is still unknown
func getLocation(instruction []string, locations map[string]Point) (Point, bool) {
	switch instruction[2] {
	case "at":
		return toPoint(instruction[3]), true
	case "between":
		first, firstExists := locations[instruction[3]]
		second, secondExists := locations[instruction[5]]
		middle := Point{X: (first.X + second.X) / 2, Y: (first.Y + second.Y) / 2}
		return middle, firstExists && secondExists
	default:
		offset := toPoint(instruction[2])
		start, exists := locations[instruction[4]]
		return Point{X: start.X + offset.X, Y: start.Y + offset.Y}, exists
	}
}

func findTarget(instructions [][]string) Point {
	locations := make(map[string]Point)

	// Keep going through the instructions, each pass can use the locations found in the last one
	for range instructions {
		for _, instruction := range instructions {
			location, exists := getLocation(instruction, locations)
			if exists {
				locations[instruction[0]] = location
			}
		}

		location, exists := locations[target]
		if exists {
			return location
		}
	}

	return Point{}
}

func main() {
	instructions := getInstructionsFromFile("data")
	location := findTarget(instructions)

	fmt.Printf("%d,%d\n", location.X, location.Y)
}
