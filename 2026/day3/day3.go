package day3_2026

import (
	"fmt"

	utils "github.com/adettinger/adventOfCode-Go/utils"
)

const fileName = "2026/day3/input.txt"

func Run() {
	lines := utils.ReadFileToSlice(fileName)
	result, err := CountSquares(lines)
	if err != nil {
		fmt.Errorf("Error: %q", err)
	}
	fmt.Println("Count: ", result)
}

func CountSquares(lines []string) (int, error) {
	count := 0
	// Look at possible top-lefts
	for j := 0; j < len(lines)-1; j++ {
		fmt.Println("Processing row ", j+1)
		for i := 0; i < len(lines[j])-1; i++ {
			if lines[j][i] == '#' {
				count += isTopLeft(lines, i, j)
			}
		}
	}
	return count, nil
}

func isTopLeft(lines []string, i int, j int) int {
	count := 0

	// Loop through possible top right (>i, >=j)
	for x := i + 1; x < len(lines[j]); x++ {
		for y := j; y < len(lines); y++ {
			if lines[y][x] == '#' {
				hor_dist := x - i
				ver_dist := y - j
				if j+ver_dist+hor_dist < len(lines) && i-ver_dist >= 0 &&
					lines[j+ver_dist+hor_dist][i+hor_dist-ver_dist] == '#' &&
					lines[j+hor_dist][i-ver_dist] == '#' {
					count++
				}
			}
		}
	}

	return count
}

func isTopLeftOrthoganal(lines []string, i int, j int) int {
	count := 0
	for x := i + 1; x < len(lines[j]); x++ {
		if lines[j][x] == '#' { //top right
			dist := x - i
			if j+dist < len(lines) && lines[j+dist][i] == '#' && lines[j+dist][x] == '#' {
				count++
			}
		}
	}
	return count
}
