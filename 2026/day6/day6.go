package day6_2026

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/adettinger/adventOfCode-Go/utils"
)

const fileName = "2026/day6/input.txt"
const testInput = "2026/day6/testInput.txt"

var wireMap map[int][]int = make(map[int][]int)
var corners = make([]int, 0)
var edges = make([]int, 0)
var inside = make([]int, 0)
var sideLength int

var gridLayout [][]int

func Run() {
	ParseInput(utils.ReadFileToSlice(testInput))
	AnalyzeWireMap()
	BuildLayout()
}

func ParseInput(input []string) {
	for _, line := range input {
		lineParts := strings.Split(line, "-")
		baseIndex, _ := strconv.Atoi(lineParts[0])
		connectionStrings := strings.Split(lineParts[1], ",")

		for _, bIndex := range connectionStrings {
			bIndexConv, _ := strconv.Atoi(bIndex)
			if !slices.Contains(wireMap[baseIndex], bIndexConv) { //Prevent duplicates
				wireMap[baseIndex] = append(wireMap[baseIndex], bIndexConv)
				wireMap[bIndexConv] = append(wireMap[bIndexConv], baseIndex)
			}
		}
	}
}

func AnalyzeWireMap() {
	for key, val := range wireMap {
		switch len(val) {
		case 2:
			corners = append(corners, key)
		case 3:
			edges = append(edges, key)
		case 4:
			inside = append(inside, key)
		default:
			fmt.Printf("Error: %d had %d connections\n", key, len(val))
		}
	}

	fmt.Println(wireMap)

	fmt.Printf("%d lights found\n", len(wireMap))
	fmt.Printf("Corners: %v\nEdges: %v\nInside: %v\n", corners, edges, inside)
}

func BuildLayout() {
	// Initialize my grid layout
	sideLength = int(math.Round(math.Sqrt(float64(len(wireMap)))))
	gridLayout = make([][]int, sideLength)
	for i, _ := range gridLayout {
		gridLayout[i] = make([]int, sideLength)
	}
	// Pick a corner, follow the edges, then fill the inside
	gridLayout[0][0] = corners[0]
	gridLayout[0][1] = wireMap[corners[0]][0]
	BuildTopEdge()
	for i := 1; i < sideLength; i++ {
		err := BuildNonTopRow(i)
		if err != nil {
			fmt.Println(err)
			break
		}
	}
	fmt.Println(gridLayout[0])
	fmt.Println(gridLayout[1])
	fmt.Println(gridLayout[2])
}

// First 2 values must already be set
// Edges, corners and inside must already be set
func BuildTopEdge() error {
	// First should be a corner
	if !slices.Contains(corners, gridLayout[0][0]) {
		return fmt.Errorf("First point %d must be a corner", gridLayout[0][0])
	}
	// Next should be an edge
	if !slices.Contains(edges, gridLayout[0][1]) {
		return fmt.Errorf("Second point %d must be an edge", gridLayout[0][1])
	}

	// Fill edges
	for i := 2; i < sideLength; i++ {
		prevNeighbors := wireMap[gridLayout[0][i-1]]
		for _, v := range prevNeighbors {
			if gridLayout[0][i-2] != v && (slices.Contains(edges, v) || slices.Contains(corners, v)) {
				gridLayout[0][i] = v
				break
			}
		}
	}
	return nil
}

func BuildNonTopRow(row int) error {
	fmt.Println("Processing row: ", row)
	// First corner
	aboveNeighbors := wireMap[gridLayout[row-1][0]]

	for _, v := range aboveNeighbors {
		if v != gridLayout[row-1][1] && (row == 1 || v != gridLayout[row-2][0]) {
			gridLayout[row][0] = v
		}
	}

	// Find new value from intersection of shared neighbors between left and up
	for i := 1; i < sideLength; i++ {
		intersection := Intersect(wireMap[gridLayout[row][i-1]], wireMap[gridLayout[row-1][i]])
		if len(intersection) != 2 {
			return fmt.Errorf("Found %d shared neighbors beween %d and %d", len(intersection), gridLayout[row][i-1], gridLayout[row-1][i])
		}

		for _, v := range intersection {
			if v != gridLayout[row-1][row-1] {
				gridLayout[row][i] = v
				break
			}
		}
	}
	return nil
}

func Intersect(a, b []int) []int {
	out := make([]int, 0)
	for _, v := range a {
		if slices.Contains(b, v) {
			out = append(out, v)
		}
	}
	return out
}
