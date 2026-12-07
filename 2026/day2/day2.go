package day2_2026

import (
	"fmt"
	"io"
	"os"

	utils "github.com/adettinger/adventOfCode-Go/utils"
)

const fileName = "2026/day2/input.txt"

var moveMap map[rune]int = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func Run() {
	commands := utils.ReadFileToSlice(fileName)[0]
	fmt.Println("Found longest path: ", LongestCommandPath(commands, os.Stdout))
}

func CalculateDistanceBetweenMoves(moveA int, moveB int) int {
	d := (moveB - moveA) % 6
	if d < 1 {
		d += 6
	}
	return d
}

func LongestCommandPath(commands string, out io.Writer) int {
	freq := utils.CreateFrequencyMapFromString(commands)
	fmt.Println(freq)
	mapString := ""
	for k, v := range freq {
		mapString += fmt.Sprintf("%q:%d ", k, v)
	}
	fmt.Fprintln(out, "Freq: ", mapString)

	order := "rvbgyo"
	currPos := 0
	dist := 0

	for _, val := range order {
		if freq[val] > 0 {
			dist += CalculateDistanceBetweenMoves(currPos, moveMap[val])
			currPos = moveMap[val]

			dist += (freq[val] - 1) * 6
		}
	}

	return dist
}

func ProcessCommands(commands string) (int, error) {
	oldMove := 0 //Start at r
	total := 0

	for _, move := range commands {
		newMove, ok := moveMap[move]
		if !ok {
			return 0, fmt.Errorf("move %q not found in map", move)
		}

		total += CalculateDistanceBetweenMoves(oldMove, newMove)
		oldMove = newMove
	}
	return total, nil
}
