package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

const maxPresses = 3
const maxNumber = 9999 // the screen only fits four digits

func getButtonsFromFile(fileName string) []string {
	data, err := os.ReadFile(fileName)
	if err != nil {
		log.Fatal(err)
	}

	var buttons []string
	for _, button := range strings.Fields(string(data)) {
		buttons = append(buttons, strings.Trim(button, "[]"))
	}

	return buttons
}

func toNumber(text string) int {
	number, err := strconv.Atoi(text)
	if err != nil {
		log.Fatal(err)
	}

	return number
}

func pressButton(button string, value int) int {
	digits := strconv.Itoa(value)
	oldDigits, newDigits, isReplace := strings.Cut(button, "->")

	switch {
	case button == "bksp":
		return value / 10
	case button == "oct":
		return toNumber(strconv.FormatInt(int64(value), 8))
	case isReplace:
		return toNumber(strings.ReplaceAll(digits, oldDigits, newDigits))
	case button[0] == '*':
		return value * toNumber(button[1:])
	case button[0] == '/':
		return value / toNumber(button[1:])
	default:
		return toNumber(digits + button) // a leading 0 is dropped when converting back to a number
	}
}

func getReachableNumbers(buttons []string) map[int]bool {
	reached := map[int]bool{0: true}
	current := []int{0}

	for range maxPresses {
		var next []int

		for _, value := range current {
			for _, button := range buttons {
				result := pressButton(button, value)
				if reached[result] {
					continue
				}

				reached[result] = true
				next = append(next, result)
			}
		}

		current = next
	}

	return reached
}

func getAllNumbers(buttons []string) map[int]bool {
	reached := map[int]bool{0: true}
	remaining := []int{0}

	for len(remaining) > 0 {
		value := remaining[0]
		remaining = remaining[1:]

		for _, button := range buttons {
			result := pressButton(button, value)
			if result > maxNumber || reached[result] {
				continue
			}

			reached[result] = true
			remaining = append(remaining, result)
		}
	}

	return reached
}

func calculateTotal(numbers map[int]bool) int {
	total := 0
	for number := range numbers {
		total += number
	}

	return total
}

func main() {
	buttons := getButtonsFromFile("data")

	fmt.Println(calculateTotal(getReachableNumbers(buttons))) // Task One
	fmt.Println(calculateTotal(getAllNumbers(buttons)))       // Task Two
}
