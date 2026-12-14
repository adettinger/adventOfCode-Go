package main

import (
	"fmt"

	day5_2026 "github.com/adettinger/adventOfCode-Go/2026/day5"
)

func main() {
	fmt.Println("Running main...")

	day5_2026.SetConstants([]int{9, 9, 2, 1, 9})
	day5_2026.TestAllButtons()
}
