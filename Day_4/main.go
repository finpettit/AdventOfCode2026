package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

const unknown = '?'

func getBarcodesFromFile(fileName string) []string {
	data, err := os.ReadFile(fileName)
	if err != nil {
		log.Fatal(err)
	}

	return strings.Fields(string(data))
}

func canRepeat(barcode string, length int) bool {
	instructions := make(map[int]rune)

	for index, color := range barcode {
		if color == unknown {
			continue
		}

		position := index % length // position in the instructions once they start repeating
		known, exists := instructions[position]
		if exists && known != color {
			return false
		}

		instructions[position] = color
	}

	return true
}

func calculateInstructions(barcode string) int {
	length := 1
	for !canRepeat(barcode, length) {
		length++
	}

	return length
}

func main() {
	barcodes := getBarcodesFromFile("data")
	total := 0

	for _, barcode := range barcodes {
		total += calculateInstructions(barcode)
	}

	fmt.Println(total)                                             // Task One
	fmt.Println(calculateInstructions(strings.Join(barcodes, ""))) // Task Two
}
