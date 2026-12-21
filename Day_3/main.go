package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

const marker = '#'

type Point struct {
	Row    int
	Column int
}

func getGridFromFile(fileName string) [][]byte {
	data, err := os.ReadFile(fileName)
	if err != nil {
		log.Fatal(err)
	}

	lines := strings.Split(strings.TrimSpace(string(data)), "\n")

	grid := make([][]byte, len(lines))
	for index, line := range lines {
		grid[index] = []byte(line)
	}

	return grid
}

func getMarkerPoints(grid [][]byte) []Point {
	var points []Point
	for rowIndex, row := range grid {
		for columnIndex, symbol := range row {
			if symbol == marker {
				points = append(points, Point{Row: rowIndex, Column: columnIndex})
			}
		}
	}
	return points
}

func calculateSquares(grid [][]byte) int {
	total := 0
	points := getMarkerPoints(grid)

	markers := make(map[Point]bool)
	for _, point := range points {
		markers[point] = true
	}

	for _, firstCorner := range points {
		for _, secondCorner := range points {
			if firstCorner == secondCorner {
				continue
			}

			rowDistance := secondCorner.Row - firstCorner.Row
			columnDistance := secondCorner.Column - firstCorner.Column

			thirdCorner := Point{
				Row:    secondCorner.Row + columnDistance,
				Column: secondCorner.Column - rowDistance,
			}
			fourthCorner := Point{
				Row:    firstCorner.Row + columnDistance,
				Column: firstCorner.Column - rowDistance,
			}

			if markers[thirdCorner] && markers[fourthCorner] {
				total++
			}
		}
	}

	return total / 4 // divide by 4, as each square is found once from each of its sides, stops duplication
}

func main() {
	grid := getGridFromFile("data")
	fmt.Println(calculateSquares(grid))
}
