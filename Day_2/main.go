package main

import (
	"fmt"
	"log"
	"os"
	"slices"
	"unicode"
)

var waypoints = [6]rune{'r', 'o', 'y', 'g', 'b', 'v'}

func calculateDistance(start, end rune) int {
	startIndex := slices.Index(waypoints[:], start)
	endIndex := slices.Index(waypoints[:], end)

	distance := (endIndex - startIndex)
	if distance <= 0 {
		distance += len(waypoints)
	}

	return distance
}

func main() {
	data, err := os.ReadFile("data")
	if err != nil {
		log.Fatal(err)
	}

	prev := 'r'
	total := 0

	for _, point := range string(data) {
		if unicode.IsSpace(point) {
			continue
		}

		total += calculateDistance(prev, point)
		prev = point
	}

	fmt.Println(total)
}
