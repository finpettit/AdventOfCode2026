package main

import (
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
)

const damaged = "."
const obstruction = "#"
const allShapes = "|-F7LJ"

type Direction struct {
	Row      int
	Column   int
	Side     string
	Opposite string
}

var directions = []Direction{
	{Row: -1, Column: 0, Side: "up", Opposite: "down"},
	{Row: 1, Column: 0, Side: "down", Opposite: "up"},
	{Row: 0, Column: -1, Side: "left", Opposite: "right"},
	{Row: 0, Column: 1, Side: "right", Opposite: "left"},
}

var connections = map[rune]string{
	'|': "up down",
	'-': "left right",
	'F': "down right",
	'7': "down left",
	'L': "up right",
	'J': "up left",
}

type ShapeCheck func(board [][]string, row, column int, shape rune) bool

var printTimes = map[rune]int{'|': 2, '-': 3, 'F': 5, '7': 7, 'L': 11, 'J': 13}

// Each tile is stored as a string of every shape it could still be
func getBoardFromFile(fileName string) [][]string {
	data, err := os.ReadFile(fileName)
	if err != nil {
		log.Fatal(err)
	}

	var board [][]string
	for _, line := range strings.Fields(string(data)) {
		var row []string
		for _, tile := range strings.Split(line, "") {
			if tile == damaged {
				tile = allShapes
			}
			row = append(row, tile)
		}
		board = append(board, row)
	}

	return board
}

func getShapes(board [][]string, row, column int) string {
	if row < 0 || row >= len(board) || column < 0 || column >= len(board[row]) {
		return obstruction
	}

	return board[row][column]
}

func isPossible(board [][]string, row, column int, shape rune) bool {
	for _, direction := range directions {
		connects := strings.Contains(connections[shape], direction.Side)
		matches := false

		for _, neighbour := range getShapes(board, row+direction.Row, column+direction.Column) {
			if strings.Contains(connections[neighbour], direction.Opposite) == connects {
				matches = true
			}
		}

		if !matches {
			return false
		}
	}

	return true
}

func getPossibleShapes(board [][]string, row, column int, check ShapeCheck) string {
	possible := ""
	for _, shape := range board[row][column] {
		if check(board, row, column, shape) {
			possible += string(shape)
		}
	}

	return possible
}

func updateBoard(board [][]string, check ShapeCheck) bool {
	changed := false

	for row := range board {
		for column, shapes := range board[row] {
			if len(shapes) == 1 {
				continue
			}

			board[row][column] = getPossibleShapes(board, row, column, check)
			if board[row][column] != shapes {
				changed = true
			}
		}
	}

	return changed
}

func deduceShapes(board [][]string, check ShapeCheck) {
	changed := true
	for changed {
		changed = updateBoard(board, check)
	}
}

func calculatePrintTime(board [][]string) int {
	total := 0
	for row := range board {
		for column, shapes := range board[row] {
			if shapes == obstruction || len(shapes) > 1 {
				continue
			}

			shape := rune(shapes[0])
			total += printTimes[shape] * (1 + row + column*1000)
		}
	}

	return total
}

func getLoopLength(board [][]string, startRow, startColumn int) int {
	row, column := startRow, startColumn
	previousSide := ""
	length := 0

	for len(board[row][column]) == 1 {
		shape := rune(board[row][column][0])

		for _, direction := range directions {
			if direction.Side != previousSide && strings.Contains(connections[shape], direction.Side) {
				row += direction.Row
				column += direction.Column
				previousSide = direction.Opposite
				break
			}
		}

		length++
		if row == startRow && column == startColumn {
			return length
		}
	}

	return 0
}

// A board is broken if a tile has no shapes left, or if a loop leaves out some of the traces
func isBroken(board [][]string, row, column int) bool {
	traces := 0
	for _, tiles := range board {
		if slices.Contains(tiles, "") {
			return true
		}

		for _, shapes := range tiles {
			if shapes != obstruction {
				traces++
			}
		}
	}

	length := getLoopLength(board, row, column)
	return length > 0 && length < traces
}

func tryShape(board [][]string, row, column int, shape rune) bool {
	if !isPossible(board, row, column, shape) {
		return false
	}

	var attempt [][]string
	for _, tiles := range board {
		attempt = append(attempt, slices.Clone(tiles))
	}

	attempt[row][column] = string(shape)
	deduceShapes(attempt, isPossible)

	return !isBroken(attempt, row, column)
}

func main() {
	board := getBoardFromFile("data")

	deduceShapes(board, isPossible)
	fmt.Println(calculatePrintTime(board)) // Task One

	deduceShapes(board, tryShape)
	fmt.Println(calculatePrintTime(board)) // Task Two
}
