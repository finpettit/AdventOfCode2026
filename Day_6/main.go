package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

const targetLight = "2026"

type Point struct {
	X int
	Y int
}

var knownPoints = map[string]Point{
	"1": {X: 47, Y: 30},
	"2": {X: 29, Y: 59},
	"3": {X: 56, Y: 35},
}

func getLightsFromFile(fileName string) map[string][]string {
	data, err := os.ReadFile(fileName)
	if err != nil {
		log.Fatal(err)
	}

	lights := make(map[string][]string)
	for _, line := range strings.Fields(string(data)) {
		light, connections, _ := strings.Cut(line, "-")

		// Connections go both ways, so store it for each light
		for _, connection := range strings.Split(connections, ",") {
			lights[light] = append(lights[light], connection)
			lights[connection] = append(lights[connection], light)
		}
	}

	return lights
}

func getCorners(lights map[string][]string) []string {
	var corners []string
	for light, connections := range lights {
		if len(connections) == 2 {
			corners = append(corners, light)
		}
	}

	return corners
}

func getDistances(lights map[string][]string, start string) map[string]int {
	distances := map[string]int{start: 0}
	remaining := []string{start}

	for len(remaining) > 0 {
		light := remaining[0]
		remaining = remaining[1:]

		for _, connection := range lights[light] {
			_, exists := distances[connection]
			if exists {
				continue
			}

			distances[connection] = distances[light] + 1
			remaining = append(remaining, connection)
		}
	}

	return distances
}

func findMiddle(lights map[string][]string) string {
	var cornerDistances []map[string]int
	for _, corner := range getCorners(lights) {
		cornerDistances = append(cornerDistances, getDistances(lights, corner))
	}

	for light := range lights {
		isMiddle := true
		for _, distances := range cornerDistances {
			if distances[light] != cornerDistances[0][light] {
				isMiddle = false
			}
		}

		if isMiddle {
			return light // only the middle light is the same distance from every corner
		}
	}

	return ""
}

func getPoints(lights map[string][]string, left, right string) map[string]Point {
	leftDistances := getDistances(lights, left)
	rightDistances := getDistances(lights, right)

	// Moving right gets closer to the right corner, moving down gets further from both
	points := make(map[string]Point)
	for light := range lights {
		points[light] = Point{
			X: (leftDistances[light] - rightDistances[light]) / 2,
			Y: (leftDistances[light] + rightDistances[light]) / 2,
		}
	}

	// Move the whole grid so that light 1 is in the correct place
	moveX := knownPoints["1"].X - points["1"].X
	moveY := knownPoints["1"].Y - points["1"].Y
	for light, point := range points {
		points[light] = Point{X: point.X + moveX, Y: point.Y + moveY}
	}

	return points
}

func findTarget(lights map[string][]string) Point {
	corners := getCorners(lights)

	// Each pair of corners gives a different rotation or flip, only one will match
	for _, left := range corners {
		for _, right := range corners {
			if left == right {
				continue
			}

			points := getPoints(lights, left, right)
			if points["2"] == knownPoints["2"] && points["3"] == knownPoints["3"] {
				return points[targetLight]
			}
		}
	}

	return Point{}
}

func main() {
	lights := getLightsFromFile("data")
	target := findTarget(lights)

	fmt.Println(findMiddle(lights))           // Task One
	fmt.Printf("%d,%d\n", target.X, target.Y) // Task Two
}
