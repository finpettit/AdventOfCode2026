package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

const wall = '#'
const workshop = 'T'
const expansions = 8

// Positions in directions
const right = 1
const left = 3

type Point struct {
	Row    int
	Column int
}

type Room struct {
	Recursive []string
	Mundane   []string
}

type Door struct {
	Point Point
	Side  int
}

// The steps between each pair of doors in a room, 0 if they don't connect
type Routes [4][4]int

var directions = []Point{
	{Row: -1, Column: 0},
	{Row: 0, Column: 1},
	{Row: 1, Column: 0},
	{Row: 0, Column: -1},
}

func getRoomsFromFile(fileName string) map[byte]Room {
	data, err := os.ReadFile(fileName)
	if err != nil {
		log.Fatal(err)
	}

	rooms := make(map[byte]Room)
	for _, section := range strings.Split(string(data), "Room ")[1:] {
		lines := strings.Fields(section)
		size := len(lines) / 2
		rooms[lines[0][1]] = Room{Recursive: lines[1 : size+1], Mundane: lines[size+1:]}
	}

	return rooms
}

func move(point, direction Point) Point {
	return Point{Row: point.Row + direction.Row, Column: point.Column + direction.Column}
}

func isOutside(grid []string, point Point) bool {
	return point.Row < 0 || point.Row >= len(grid) || point.Column < 0 || point.Column >= len(grid)
}

func getDoor(grid []string, side int) Door {
	middle := len(grid) / 2
	point := Point{
		Row:    middle + directions[side].Row*middle,
		Column: middle + directions[side].Column*middle,
	}

	return Door{Point: point, Side: side}
}

func getDistances(grid []string, start Point) map[Point]int {
	distances := map[Point]int{start: 0}
	remaining := []Point{start}

	for len(remaining) > 0 {
		point := remaining[0]
		remaining = remaining[1:]

		for _, direction := range directions {
			next := move(point, direction)
			_, visited := distances[next]
			if visited || isOutside(grid, next) || grid[next.Row][next.Column] == wall {
				continue
			}

			distances[next] = distances[point] + 1
			remaining = append(remaining, next)
		}
	}

	return distances
}

func getDoorDistances(grid []string, start Door, routes map[byte]Routes) map[Door]int {
	distances := map[Door]int{start: 0}
	remaining := []Door{start}

	for len(remaining) > 0 {
		door := remaining[0]
		remaining = remaining[1:]
		room := grid[door.Point.Row][door.Point.Column]

		for side, direction := range directions {
			next := Door{Point: door.Point, Side: side}
			steps := routes[room][door.Side][side]

			// Step through the current door into the next room
			if side == door.Side {
				next = Door{Point: move(door.Point, direction), Side: (side + 2) % 4}
				steps = 1
			}

			total := distances[door] + steps
			previous, visited := distances[next]
			if steps == 0 || isOutside(grid, next.Point) || visited && previous <= total {
				continue
			}

			distances[next] = total
			remaining = append(remaining, next)
		}
	}

	return distances
}

func getMundaneRoutes(room Room) Routes {
	routes := Routes{}
	for start := range directions {
		distances := getDistances(room.Mundane, getDoor(room.Mundane, start).Point)
		for end := range directions {
			routes[start][end] = distances[getDoor(room.Mundane, end).Point]
		}
	}

	return routes
}

func getRecursiveRoutes(room Room, previous map[byte]Routes) Routes {
	routes := Routes{}
	for start := range directions {
		distances := getDoorDistances(room.Recursive, getDoor(room.Recursive, start), previous)
		for end := range directions {
			routes[start][end] = distances[getDoor(room.Recursive, end)]
		}
	}

	return routes
}

// Only the middle door on each side of an expanded room leads anywhere, so each room only needs four doors
func calculateSteps(rooms map[byte]Room) int {
	routes := make(map[byte]Routes)
	for name, room := range rooms {
		routes[name] = getMundaneRoutes(room)
	}

	for range expansions + 1 {
		expanded := make(map[byte]Routes)
		for name, room := range rooms {
			expanded[name] = getRecursiveRoutes(room, routes)
		}

		routes = expanded
	}

	return routes[workshop][left][right]
}

func main() {
	rooms := getRoomsFromFile("data")
	fmt.Println(calculateSteps(rooms))
}
