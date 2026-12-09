package day3_2026

import (
	"fmt"
	"testing"

	"github.com/adettinger/adventOfCode-Go/testutils"
)

var orthoganalOnlyCases = []struct {
	input  []string
	output int
}{
	{
		[]string{
			"#...#",
			".....",
			".....",
			".....",
			"#...#",
		},
		1,
	},
	{
		[]string{
			"#...#",
			".....",
			"..###",
			".....",
			"#.#.#",
		},
		2,
	},
	{
		[]string{
			"#.#.#",
			".....",
			"#.#.#",
			".....",
			"#.#.#",
		},
		5,
	},
	{
		[]string{
			"#####",
			"#####",
			"#####",
			"#####",
			"#####",
		},
		30,
	},
}

var allCases = []struct {
	input  []string
	output int
}{
	{
		[]string{
			"#...#",
			".....",
			".....",
			".....",
			"#...#",
		},
		1,
	},
	{
		[]string{
			"#...#",
			".....",
			"..###",
			".....",
			"#.#.#",
		},
		2,
	},
	{
		[]string{
			".#...",
			"....#",
			".....",
			"#....",
			"...#.",
		},
		1,
	},
	{
		[]string{
			"..#..",
			".....",
			"#...#",
			".....",
			"..#..",
		},
		1,
	},
	{
		[]string{
			"....#..",
			".......",
			"#......",
			".......",
			"......#",
			".......",
			"..#....",
		},
		1,
	},
	{
		[]string{
			"..#....",
			"....#..",
			".#....#",
			"...#...",
			"#....#.",
			"..#....",
			"....#..",
		},
		6,
	},
	{
		[]string{
			"#.###",
			".##.#",
			"##.##",
			".#.#.",
			".##.#",
		},
		5,
	},
	{
		[]string{
			"#######",
			"#######",
			"#######",
			"#######",
			"#######",
			"#######",
			"#######",
		},
		196,
	},
	{
		[]string{
			"#.#.#",
			".....",
			"#.#.#",
			".....",
			"#.#.#",
		},
		6,
	},
}

func TestCountSquaresOrthoganal(t *testing.T) {

	for index, tt := range allCases {
		t.Run(fmt.Sprint("case ", index), func(t *testing.T) {
			output, _ := CountSquares(tt.input)
			testutils.AssertInts(t, output, tt.output)
		})
	}
}
