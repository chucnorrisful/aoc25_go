package _6

import (
	"aoc25/helpers"
	"slices"
	"strings"
)

func D2() {
	inp := helpers.ReadFileAsLines(2, 1)[0]
	wps := "roygbv"

	execPrg := func(prg string) int {
		acc := 0
		ind := 0
		for _, c := range prg {
			next := strings.Index(wps, string(c))

			agg := 0
			if next > ind {
				agg = next - ind
			} else {
				agg = 6 - ind + next
			}
			ind = next
			acc += agg
		}
		return acc
	}

	reInp := []byte(inp)

	slices.SortFunc(reInp, func(a, b byte) int {
		if a == b {
			return 0
		}
		if a == 'r' {
			return -1
		}
		if b == 'r' {
			return 1
		}
		aInd, bInd := strings.Index(wps, string(a)), strings.Index(wps, string(b))
		return bInd - aInd
	})

	helpers.P(helpers.R, execPrg(inp))           //PT1
	helpers.P(helpers.R, execPrg(string(reInp))) //PT2
}

func D2_Mat() {
	var matrix = [][]string{
		{"ro", "oy", "yg", "gb", "bv", "vr"}, // 1
		{"ry", "og", "yb", "gv", "br", "vo"}, // 2
		{"rg", "ob", "yv", "gr", "bo", "vy"}, // 3
		{"rb", "ov", "yr", "go", "by", "vg"}, // 4
		{"rv", "or", "yo", "gy", "bg", "vb"}, // 5
		{"rr", "oo", "yy", "gg", "bb", "vv"}, // 6
	}

	chars := []byte(helpers.ReadFileAsLines(2, 1)[0])

	walk := func(chars []byte) int {
		if len(chars) == 0 {
			return 0
		}

		// Build lookup map
		m := make(map[string]int)
		for i, row := range matrix {
			for _, val := range row {
				m[val] = i + 1
			}
		}

		// Build pair keys starting from 'r'
		keys := make([]string, 0, len(chars))
		keys = append(keys, "r"+string(chars[0]))
		for i := 0; i < len(chars)-1; i++ {
			keys = append(keys, string(chars[i])+string(chars[i+1]))
		}

		// Sum walked distance
		walkedDist := 0
		for _, key := range keys {
			walkedDist += m[key]
		}
		return walkedDist
	}

	// Teil 1
	helpers.P(helpers.R, "Teil 1:", walk(chars))

	// Teil 2
	order := "rvbgyo"
	slices.SortFunc(chars, func(a, b byte) int {
		return strings.Index(order, string(a)) - strings.Index(order, string(b))
	})
	helpers.P(helpers.R, walk(chars))
}
