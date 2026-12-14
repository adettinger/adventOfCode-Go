package day4_2026

import (
	"bytes"
	"fmt"

	utils "github.com/adettinger/adventOfCode-Go/utils"
)

const fileName = "2026/day4/input.txt"

func Run() {
	lines := utils.ReadFileToSlice(fileName)
	total := 0
	for i, val := range lines {
		fmt.Println("Processing line ", i)
		total += processLine(val)
	}
	fmt.Println("Total: ", total)
}

// Assuming all ascii characters as input
func processLine(line string) int {
	minLen := 1

	for minLen < len(line) {
		key := bytes.Repeat([]byte("?"), minLen)
		workingKey := true
		for i := 0; i < len(line); i++ {
			if line[i] == '?' {
				continue
			} else {
				if key[i%minLen] == '?' {
					key[i%minLen] = line[i]
				} else {
					if key[i%minLen] == line[i] {
						continue
					} else {
						// key and string do not match
						workingKey = false
						break
					}
				}
			}
		}

		if workingKey {
			return minLen
		}
		minLen++
	}

	return len(line)
}
