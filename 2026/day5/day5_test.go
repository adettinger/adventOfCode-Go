package day5_2026

import (
	"strconv"
	"testing"

	"github.com/adettinger/adventOfCode-Go/testutils"
)

var testingConsts []int = []int{9, 9, 2, 1, 9}

func TestRun(t *testing.T) {
	buttons := ParseInput("[9] [*9] [/2] [1->9] [oct] [bksp]")
	output := TestAllButtons(buttons)
	testutils.AssertInts(t, output, 35332647)
}

func setTestConstants() {
	SetConstants(testingConsts)
}

func TestSetConstants(t *testing.T) {
	setTestConstants()
	testutils.AssertInts(t, appendConstant, 9)
	testutils.AssertInts(t, multiplyConstant, 9)
	testutils.AssertInts(t, divideConstant, 2)
	testutils.AssertBytes(t, replaceConstantA, "1"[0])
	testutils.AssertBytes(t, replaceConstantB, "9"[0])
}

func TestAppend(t *testing.T) {
	setTestConstants()
	cases := []struct {
		input  int
		output int
	}{
		{9, 99},
		{1, 19},
		{0, 9},
	}

	for _, tt := range cases {
		t.Run(strconv.Itoa(tt.input), func(t *testing.T) {
			testutils.AssertInts(t, tt.output, append(tt.input))
		})
	}
}

func TestMultiply(t *testing.T) {
	setTestConstants()
	cases := []struct {
		input  int
		output int
	}{
		{0, 0},
		{1, 9},
		{9, 81},
		{2, 18},
	}

	for _, tt := range cases {
		t.Run(strconv.Itoa(tt.input), func(t *testing.T) {
			testutils.AssertInts(t, tt.output, multiply(tt.input))
		})
	}
}

func TestDivide(t *testing.T) {
	setTestConstants()
	cases := []struct {
		input  int
		output int
	}{
		{5, 2},
		{10, 5},
		{0, 0},
	}

	for _, tt := range cases {
		t.Run(strconv.Itoa(tt.input), func(t *testing.T) {
			testutils.AssertInts(t, tt.output, divide(tt.input))
		})
	}
}

func TestReplace(t *testing.T) {
	setTestConstants()
	cases := []struct {
		input  int
		output int
	}{
		{101, 909},
		{0, 0},
	}

	for _, tt := range cases {
		t.Run(strconv.Itoa(tt.input), func(t *testing.T) {
			testutils.AssertInts(t, tt.output, replace(tt.input))
		})
	}
}

func TestOct(t *testing.T) {
	cases := []struct {
		input  int
		output int
	}{
		{123, 173},
		{173, 255},
		{0, 0},
	}

	for _, tt := range cases {
		t.Run(strconv.Itoa(tt.input), func(t *testing.T) {
			testutils.AssertInts(t, tt.output, oct(tt.input))
		})
	}
}

func TestBksp(t *testing.T) {
	cases := []struct {
		input  int
		output int
	}{
		{0, 0},
		{26, 2},
		{2, 0},
	}

	for _, tt := range cases {
		t.Run(strconv.Itoa(tt.input), func(t *testing.T) {
			testutils.AssertInts(t, tt.output, bksp(tt.input))
		})
	}
}
