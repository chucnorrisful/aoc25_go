package _6

import (
	"aoc25/helpers"
	"fmt"
	"slices"
	"strconv"
)

func D1() {
	input := helpers.ReadFileAsLines(1, 1)

	cnts := make(map[int]int)
	for _, lin := range input {
		id, _ := strconv.Atoi(lin)
		cnts[id]++
	}

	ids := make([]int, 0, len(cnts))
	for id, _ := range cnts {
		ids = append(ids, id)
	}

	slices.SortFunc(ids, func(a, b int) int {
		return cnts[b] - cnts[a]
	})

	fmt.Println(cnts[ids[0]], cnts[ids[1]], cnts[ids[2]])
	fmt.Println(ids[0], ids[1], ids[2])
	fmt.Println(ids[0] * ids[1] * ids[2])

	lid := len(ids) - 1
	fmt.Println(ids[lid] * ids[lid-1] * ids[lid-2])
}
