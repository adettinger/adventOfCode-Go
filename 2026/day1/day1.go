package day1_2026

import (
	"errors"
	"fmt"
	"strconv"

	utils "github.com/adettinger/adventOfCode-Go/utils"
)

const fileName = "2026/day1/input.txt"

type entry struct {
	key   string
	count int
}

// better reports whether a ranks ahead of b: higher count wins,
// ties broken by smaller key so results are deterministic.
func better(a, b entry) bool {
	if a.count != b.count {
		return a.count > b.count
	}
	return a.key < b.key
}

func worse(a, b entry) bool {
	if a.count != b.count {
		return a.count < b.count
	}
	return a.key > b.key
}

func Run() {
	ProcessIDsFromFile()
}

func ProcessIDsFromFile() {
	IDs := utils.ReadFileToSlice(fileName)
	result, err := ProcessIds(IDs)
	if err != nil {
		fmt.Println(err.Error())
	} else {
		fmt.Printf("Found Result:\n %d, %d, %d\n multiply: %d\n", result[0], result[1], result[2], result[0]*result[1]*result[2])
	}
}

func ProcessIds(ids []string) ([]int, error) {
	keyMap := make(map[string]int)
	for _, val := range ids {
		keyMap[val]++
	}
	fmt.Println("Frequency Map: ", keyMap)

	found3 := findTop3(keyMap)

	if len(found3) < 3 {
		return nil, errors.New("need at least 3 distinct values")
	}

	result := make([]int, 0, 3)
	for _, e := range found3 {
		n, err := strconv.Atoi(e.key)
		if err != nil {
			return nil, fmt.Errorf("could not convert %q to int: %w", e.key, err)
		}
		result = append(result, n)
	}
	return result, nil
}

func findTop3(keyMap map[string]int) []entry {
	// Single pass over the map, maintaining the top 3 in ranked order
	top := make([]entry, 0, 3)
	for k, c := range keyMap {
		e := entry{key: k, count: c}

		// Find where e belongs among the current leaders
		pos := len(top)
		for i, t := range top {
			if worse(e, t) {
				pos = i
				break
			}
		}
		if pos >= 3 {
			continue // not good enough to make the top 3
		}

		// Insert at pos, shifting the rest down; drop the 4th if present
		top = append(top, entry{})
		copy(top[pos+1:], top[pos:])
		top[pos] = e
		if len(top) > 3 {
			top = top[:3]
		}
	}
	return top
}
