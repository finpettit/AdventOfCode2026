package main

import (
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
	"strings"
)

const target = "SHOVEL"
const barrel = "X"
const maxPasses = 100000

type Point struct {
	X int
	Y int
}

type Guess struct {
	X float64
	Y float64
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

// Move the guesses in an instruction closer together, so that the instruction becomes true
func adjustGuesses(instruction []string, guesses map[string]*Guess) {
	location := guesses[instruction[0]]

	if instruction[2] == "at" {
		point := toPoint(instruction[3])
		*location = Guess{X: float64(point.X), Y: float64(point.Y)}
		return
	}

	first := guesses[instruction[len(instruction)-1]]
	second := first
	offset := Point{}

	if instruction[2] == "between" {
		second = guesses[instruction[3]]
	} else {
		offset = toPoint(instruction[2])
	}

	differenceX := (first.X+second.X)/2 + float64(offset.X) - location.X
	differenceY := (first.Y+second.Y)/2 + float64(offset.Y) - location.Y

	for _, guess := range []*Guess{first, second} {
		guess.X -= differenceX / 3
		guess.Y -= differenceY / 3
	}

	location.X += differenceX * 2 / 3
	location.Y += differenceY * 2 / 3
}

func findBarrel(instructions [][]string) Point {
	guesses := map[string]*Guess{barrel: {}}
	for _, instruction := range instructions {
		guesses[instruction[0]] = &Guess{}

		if instruction[2] != "at" {
			guesses[instruction[len(instruction)-1]] = &Guess{}
		}
		if instruction[2] == "between" {
			guesses[instruction[3]] = &Guess{}
		}
	}

	for range maxPasses {
		for _, instruction := range instructions {
			adjustGuesses(instruction, guesses)
		}
	}

	location := guesses[barrel]
	return Point{X: int(math.Round(location.X)), Y: int(math.Round(location.Y))}
}

func main() {
	instructions := getInstructionsFromFile("data")
	shovelLocation := findTarget(instructions)
	barrelLocation := findBarrel(instructions)

	fmt.Printf("%d,%d\n", shovelLocation.X, shovelLocation.Y) // Task One
	fmt.Printf("%d,%d\n", barrelLocation.X, barrelLocation.Y) // Task Two
}
