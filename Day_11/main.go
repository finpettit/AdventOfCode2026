package main

import (
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

const itemNumber = 2026

type Range struct {
	Start int
	End   int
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

func shouldRun(instruction []string, value int) bool {
	if !slices.Contains(instruction, "if") {
		return true
	}

	limit := toNumber(instruction[8])
	if instruction[7] == "<" {
		return value < limit
	}

	return value > limit
}

func runInstruction(instruction []string, value int) int {
	if !shouldRun(instruction, value) {
		return value
	}

	if instruction[3] == "+" {
		return value + toNumber(instruction[4])
	}

	return toNumber(instruction[2]) - value
}

func findLocation(instructions [][]string, item int) int {
	value := item
	for _, instruction := range instructions {
		value = runInstruction(instruction, value)
	}

	return value
}

func undoInstruction(instruction []string, values Range) Range {
	if instruction[3] == "+" {
		amount := toNumber(instruction[4])
		return Range{Start: values.Start - amount, End: values.End - amount}
	}

	amount := toNumber(instruction[2])
	return Range{Start: amount - values.End, End: amount - values.Start}
}

// Split a range into the values that would run the instruction and the values that would skip it
func splitRange(instruction []string, values Range) (Range, Range) {
	if !slices.Contains(instruction, "if") {
		return values, Range{Start: 0, End: -1}
	}

	limit := toNumber(instruction[8])
	if instruction[7] == "<" {
		return Range{Start: values.Start, End: min(values.End, limit-1)}, Range{Start: max(values.Start, limit), End: values.End}
	}

	return Range{Start: max(values.Start, limit+1), End: values.End}, Range{Start: values.Start, End: min(values.End, limit)}
}

func mergeRanges(ranges []Range) []Range {
	slices.SortFunc(ranges, func(a, b Range) int {
		return a.Start - b.Start
	})

	var merged []Range
	for _, values := range ranges {
		last := len(merged) - 1

		if values.Start > values.End {
			continue
		} else if last >= 0 && values.Start <= merged[last].End+1 {
			merged[last].End = max(merged[last].End, values.End)
		} else {
			merged = append(merged, values)
		}
	}

	return merged
}

func countLocations(instructions [][]string, item int) int {
	ranges := []Range{{Start: item, End: item}}

	for _, instruction := range slices.Backward(instructions) {
		var previous []Range
		for _, values := range ranges {
			run, _ := splitRange(instruction, undoInstruction(instruction, values))
			_, skipped := splitRange(instruction, values)
			previous = append(previous, run, skipped)
		}

		ranges = mergeRanges(previous)
	}

	total := 0
	for _, values := range ranges {
		total += values.End - values.Start + 1
	}

	return total
}

func main() {
	instructions := getInstructionsFromFile("data")

	fmt.Println(findLocation(instructions, itemNumber))   // Task One
	fmt.Println(countLocations(instructions, itemNumber)) // Task Two
}
