package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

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

func main() {
	lights := getLightsFromFile("data")
	fmt.Println(findMiddle(lights))
}
