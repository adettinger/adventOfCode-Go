package day4_2026

import (
	"testing"

	"github.com/adettinger/adventOfCode-Go/testutils"
)

func TestProcessLine(t *testing.T) {
	cases := []struct {
		input  string
		output int
	}{
		{"rgbrgbrgbr", 3},
		{"?rv", 2},
		{"o??v???y", 5},
		{"??bg?v??", 4},
		{"??b?????", 1},
		{"???", 1},
	}

	for _, tt := range cases {
		t.Run(tt.input, func(t *testing.T) {
			output := processLine(tt.input)
			testutils.AssertInts(t, output, tt.output)
		})
	}
}
