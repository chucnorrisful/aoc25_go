package _6

import (
	"aoc25/helpers"
	"fmt"
	"slices"
	"strings"
)

func D2() {
	inp := helpers.ReadFileAsLines(2, 1)[0]
	//inp = "vrvbvg"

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
			acc += agg
			//fmt.Println(ind, next, agg, acc)

			ind = next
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

	//fmt.Println(string(reInp))

	fmt.Println(execPrg(inp))
	fmt.Println(execPrg(string(reInp)))
}
