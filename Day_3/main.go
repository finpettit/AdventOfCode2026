package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

const marker = '#'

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

func calculateSquares(grid [][]byte) int {
	fmt.Println(grid)
	total := 0

	for rowIndex, row := range grid {
		for firstColumn := 0; firstColumn < len(row); firstColumn++ {
			if row[firstColumn] != marker {
				continue
			}

			for secondColumn := firstColumn + 1; secondColumn < len(row); secondColumn++ {
				if row[secondColumn] != marker {
					continue
				}

				diff := secondColumn - firstColumn
				matchingRow := rowIndex + diff

				if matchingRow >= len(grid) || secondColumn >= len(grid[matchingRow]) {
					continue
				}

				if grid[matchingRow][firstColumn] == marker && grid[matchingRow][secondColumn] == marker {
					total++
				}
			}
		}
	}

	return total
}

func main() {
	grid := getGridFromFile("data")
	fmt.Println(calculateSquares(grid))
}
