package day3_2026

import (
	"fmt"
	"testing"

	"github.com/adettinger/adventOfCode-Go/testutils"
)

func TestCountSquares(t *testing.T) {
	cases := []struct {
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

	for index, tt := range cases {
		t.Run(fmt.Sprint("case ", index), func(t *testing.T) {
			output, _ := CountSquares(tt.input)
			testutils.AssertInts(t, output, tt.output)
		})
	}
}
