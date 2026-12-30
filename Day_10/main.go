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

type Robots [12]Point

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

func getPoints(region []string, symbol rune) []Point {
	var points []Point
	for row, line := range region {
		for column, tile := range line {
			if tile == symbol {
				points = append(points, Point{Row: row, Column: column})
			}
		}
	}

	return points
}

func move(region []string, point, direction Point) Point {
	next := Point{Row: point.Row + direction.Row, Column: point.Column + direction.Column}
	if region[next.Row][next.Column] == crystal {
		return point
	}

	return next
}

func getDistances(region []string) map[Point]int {
	distances := make(map[Point]int)
	remaining := getPoints(region, shelter)

	for len(remaining) > 0 {
		point := remaining[0]
		remaining = remaining[1:]

		for _, direction := range directions {
			next := move(region, point, direction)
			_, visited := distances[next]
			if visited || region[next.Row][next.Column] == shelter {
				continue
			}

			distances[next] = distances[point] + 1
			remaining = append(remaining, next)
		}
	}

	return distances
}

func calculateInstructions(region []string, distances map[Point]int) int {
	total := 0
	for _, start := range getPoints(region, robot) {
		total += distances[start] // each robot can only reach one shelter, so they never clash
	}

	return total
}

func getFurthest(robots Robots, distances map[Point]int) int {
	furthest := 0
	for _, point := range robots {
		furthest = max(furthest, distances[point])
	}

	return furthest
}

func moveRobots(region []string, robots Robots, count int, direction Point) Robots {
	for index := range count {
		robots[index] = move(region, robots[index], direction)
	}

	return robots
}

// Always continue from the robots that could finish in the fewest instructions
func calculateBroadcasts(region []string, distances map[Point]int) int {
	start := Robots{}
	count := copy(start[:], getPoints(region, robot))

	estimate := getFurthest(start, distances)
	steps := map[Robots]int{start: 0}
	remaining := map[int][]Robots{estimate: {start}}

	for len(remaining) > 0 {
		if len(remaining[estimate]) == 0 {
			delete(remaining, estimate)
			estimate++
			continue
		}

		robots := remaining[estimate][0]
		remaining[estimate] = remaining[estimate][1:]

		if getFurthest(robots, distances) == 0 {
			return steps[robots]
		}

		for _, direction := range directions {
			next := moveRobots(region, robots, count, direction)
			previous, visited := steps[next]
			if visited && previous <= steps[robots]+1 {
				continue
			}

			steps[next] = steps[robots] + 1
			total := steps[next] + getFurthest(next, distances)
			remaining[total] = append(remaining[total], next)
		}
	}

	return 0
}

func main() {
	regions := getRegionsFromFile("data")
	singleResult := 1
	broadcastResult := 1

	for _, region := range regions {
		distances := getDistances(region)
		singleResult *= calculateInstructions(region, distances)
		broadcastResult *= calculateBroadcasts(region, distances)
	}

	fmt.Println(singleResult)    // Task One
	fmt.Println(broadcastResult) // Task Two
}
