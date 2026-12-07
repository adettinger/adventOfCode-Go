package day2_2026

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/adettinger/adventOfCode-Go/testutils"
)

func TestCalculateDistanceBetweenMoves(t *testing.T) {
	cases := []struct {
		moveA  int
		moveB  int
		output int
	}{
		{0, 1, 1},
		{1, 1, 6},
		{4, 3, 5},
	}
	for _, tt := range cases {
		t.Run(fmt.Sprintf("%d %d %d", tt.moveA, tt.moveB, tt.output), func(t *testing.T) {
			output := CalculateDistanceBetweenMoves(tt.moveA, tt.moveB)
			testutils.AssertInts(t, output, tt.output)
		})
	}
}

func TestProcessCommands(t *testing.T) {
	cases := []struct {
		input  string
		output int
	}{
		{"roygbv", 11},
		{"vbgyor", 30},
		{"vvvvvv", 35},
	}
	for _, tt := range cases {
		t.Run(tt.input, func(t *testing.T) {
			output, err := ProcessCommands(tt.input)
			testutils.AssertNoError(t, err)
			testutils.AssertInts(t, output, tt.output)
		})
	}
}

func TestLongestCommandPath(t *testing.T) {
	cases := []struct {
		input  string
		output int
	}{
		{"vrvbvg", 33},
		{"groovyyoyo", 55},
		{"roygbvroygbvroygbv", 103},
	}
	for _, tt := range cases {
		t.Run(tt.input, func(t *testing.T) {
			var buf bytes.Buffer
			output := LongestCommandPath(tt.input, &buf)

			if output != tt.output {
				t.Errorf("got %d want %d with logs: %q", output, tt.output, buf.String())
			}
		})
	}
}
