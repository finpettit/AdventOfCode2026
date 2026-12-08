package main

import (
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	// Read file and process potential error
	file, err := os.ReadFile("data")
	if err != nil {
		log.Fatal(err)
	}

	// Store file data into an integer array
	var nums []int

	for _, line := range strings.Fields(string(file)) {
		number, err := strconv.Atoi(line)
		if err != nil {
			log.Fatal(err)
		}

		nums = append(nums, number)
	}

	// Track appearances of each unique number
	appearances := map[int]int{}
	for _, number := range nums {
		appearances[number]++
	}

	counts := slices.Collect(maps.Keys(appearances))
	slices.SortFunc(counts, func(a, b int) int {
		if appearances[a] != appearances[b] {
			return appearances[b] - appearances[a] // Get the higher count first
		}
		return a - b // In event of a tie, take the smaller key first to keep accuracy on the count
	})

	// Grab top 3 results and multiply them for end result
	top := counts[:min(3, len(counts))]
	result := 1

	for _, number := range top {
		result *= number
	}

	fmt.Println(result)
}
