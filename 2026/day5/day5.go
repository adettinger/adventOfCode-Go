package day5_2026

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
)

const fileName = "2026/day5/input.txt"

var appendConstant int = 0
var multiplyConstant int = 0
var divideConstant int = 1
var replaceConstantA byte
var replaceConstantB byte

var foundVals map[int]int = map[int]int{}

func TestAllButtons() {
	walk(1, 0)

	keys := slices.Sorted(maps.Keys(foundVals))
	fmt.Printf("keys: %v\n", keys)

	total := 0
	for _, val := range keys {
		total += val
	}
	fmt.Println("Total: ", total)
}

func walk(depth int, val int) {
	maxDepth := 3
	if depth > maxDepth {
		return
	}
	steps := []func(int) int{
		append, multiply, divide, replace, oct, bksp,
	}

	for _, fn := range steps {
		newVal := fn(val)
		foundVals[newVal]++
		walk(depth+1, newVal)
	}

}

func SetConstants(input []int) error {
	if len(input) != 5 {
		return errors.New(fmt.Sprint("Invalid input length to setConstants: ", len(input)))
	}

	for i, val := range input {
		if val < 0 || val > 9 {
			return fmt.Errorf("Invalid constant setting at index: %d. Found %d", i, val)
		}
	}

	appendConstant = input[0]
	multiplyConstant = input[1]

	if input[2] < 1 {
		return errors.New(fmt.Sprint("devideConstant must not be < 1. Found: ", input[2]))
	}
	divideConstant = input[2]

	replaceConstantA = []byte(strconv.Itoa(input[3]))[0]
	replaceConstantB = []byte(strconv.Itoa(input[4]))[0]
	return nil
}

func append(input int) int {
	return (input * 10) + appendConstant
}

func multiply(input int) int {
	return input * multiplyConstant
}

func divide(input int) int {
	return input / divideConstant
}

func replace(input int) int {
	asBytes := []byte(strconv.Itoa(input))

	for i, val := range asBytes {
		if val == replaceConstantA {
			asBytes[i] = replaceConstantB
		}
	}

	output, _ := strconv.Atoi(string(asBytes))
	return output
}

func oct(input int) int {
	octalVal, _ := strconv.Atoi(fmt.Sprintf("%o", input))
	return octalVal
}

func bksp(input int) int {
	return input / 10
}
