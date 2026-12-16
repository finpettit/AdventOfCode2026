package main

import (
	"cmp"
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

func sortPoints(data []byte) []rune {
	points := []rune(string(data))
	start := slices.Index(waypoints[:], 'r')
	totalPoints := len(waypoints)

	key := func(point rune) int {
		return (start - slices.Index(waypoints[:], point) + totalPoints) % totalPoints
	}

	slices.SortStableFunc(points, func(a, b rune) int {
		return cmp.Compare(key(a), key(b))
	})

	return points
}

func total(points []rune) int {
	prev := 'r'
	total := 0

	for _, point := range points {
		if unicode.IsSpace(point) {
			continue
		}

		total += calculateDistance(prev, point)
		prev = point
	}

	return total
}

func main() {
	data, err := os.ReadFile("data")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(total([]rune(string(data)))) // Task One
	fmt.Println(total(sortPoints(data)))     // Task Two
}
