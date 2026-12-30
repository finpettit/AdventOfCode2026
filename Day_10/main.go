package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

const crystal = '#'
const robot = '@'
const shelter = 'S'

type Point struct {
	Row    int
	Column int
}

var directions = []Point{
	{Row: -1, Column: 0},
	{Row: 1, Column: 0},
	{Row: 0, Column: -1},
	{Row: 0, Column: 1},
}

func getRegionsFromFile(fileName string) [][]string {
	data, err := os.ReadFile(fileName)
	if err != nil {
		log.Fatal(err)
	}

	var regions [][]string
	for _, region := range strings.Split(string(data), "\n\n") {
		regions = append(regions, strings.Fields(region))
	}

	return regions
}

func getRobots(region []string) []Point {
	var robots []Point
	for row, line := range region {
		for column, tile := range line {
			if tile == robot {
				robots = append(robots, Point{Row: row, Column: column})
			}
		}
	}

	return robots
}

func countSteps(region []string, start Point) int {
	steps := map[Point]int{start: 0}
	remaining := []Point{start}

	for len(remaining) > 0 {
		point := remaining[0]
		remaining = remaining[1:]

		if region[point.Row][point.Column] == shelter {
			return steps[point]
		}

		for _, direction := range directions {
			next := Point{Row: point.Row + direction.Row, Column: point.Column + direction.Column}
			_, visited := steps[next]
			if visited || region[next.Row][next.Column] == crystal {
				continue
			}

			steps[next] = steps[point] + 1
			remaining = append(remaining, next)
		}
	}

	return 0
}

func calculateInstructions(region []string) int {
	total := 0
	for _, start := range getRobots(region) {
		total += countSteps(region, start) // each robot can only reach one shelter, so they never clash
	}

	return total
}

func main() {
	regions := getRegionsFromFile("data")
	result := 1

	for _, region := range regions {
		result *= calculateInstructions(region)
	}

	fmt.Println(result)
}
