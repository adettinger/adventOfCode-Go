package day5_2026

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/adettinger/adventOfCode-Go/utils"
)

const fileName = "2026/day5/input.txt"

var appendConstant int = 0
var multiplyConstant int = 0
var divideConstant int = 1
var replaceConstantA byte
var replaceConstantB byte

var foundVals map[int]int = map[int]int{}

func Run() {
	input := utils.ReadFileToSlice(fileName)[0]

	buttons := ParseInput(input)
	TestAllButtons(buttons)
}

func ParseInput(input string) []func(int) int {
	cleaned := strings.NewReplacer("[", "", "]", "").Replace(input)
	parts := strings.Split(cleaned, " ")
	fmt.Printf("Found parts: %v\n", parts)

	buttons := make([]func(int) int, len(parts))
	for i, val := range parts {
		switch {
		case val == "oct":
			buttons[i] = oct
		case val == "bksp":
			buttons[i] = bksp
		case strings.Contains(val, "->"):
			pieces := strings.Split(val, "->")
			buttons[i] = makeReplace([]byte(pieces[0])[0], []byte(pieces[1])[0])
		case strings.Contains(val, "*"):
			parsed, _ := strconv.Atoi(strings.TrimPrefix(val, "*"))
			buttons[i] = makeMultiply(parsed)
		case strings.Contains(val, "/"):
			parsed, _ := strconv.Atoi(strings.TrimPrefix(val, "/"))
			buttons[i] = makeDivide(parsed)
		default:
			parsed, _ := strconv.Atoi(val)
			buttons[i] = makeAppend(parsed)
		}
	}
	return buttons
}

func TestAllButtons(buttons []func(int) int) int {
	walk(buttons, 0)

	keys := slices.Sorted(maps.Keys(foundVals))
	fmt.Printf("keys: %v\n", keys)

	total := 0
	for _, val := range keys {
		total += val
	}
	fmt.Println("Total: ", total)
	return total
}

func walk(buttons []func(int) int, val int) {
	if val > 9999 {
		return
	}

	for _, fn := range buttons {
		newVal := fn(val)

		if foundVals[newVal] > 0 || newVal > 9999 {
			continue
		}
		foundVals[newVal]++
		walk(buttons, newVal)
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

func makeAppend(toAppend int) func(int) int {
	return func(input int) int {
		return (input * 10) + toAppend
	}
}

func append(input int) int {
	return (input * 10) + appendConstant
}

func makeMultiply(toMultiply int) func(int) int {
	return func(input int) int {
		return input * toMultiply
	}
}

func multiply(input int) int {
	return input * multiplyConstant
}

func makeDivide(toDivide int) func(int) int {
	return func(input int) int {
		return input / toDivide
	}
}

func divide(input int) int {
	return input / divideConstant
}

func makeReplace(toReplaceA byte, toReplaceB byte) func(int) int {
	return func(input int) int {
		asBytes := []byte(strconv.Itoa(input))

		for i, val := range asBytes {
			if val == toReplaceA {
				asBytes[i] = toReplaceB
			}
		}

		output, _ := strconv.Atoi(string(asBytes))
		return output
	}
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
