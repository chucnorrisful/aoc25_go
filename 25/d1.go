package _5

import (
	"aoc25"
	"strconv"
)

func d1() {
	input := main.readFileAsLines(1, 1)

	zCnt1 := 0
	zCnt2 := 0
	dial1 := 50
	dial2 := 50
	for _, in := range input {
		dir := -1
		if in[0] == 'R' {
			dir = 1
		}

		val, err := strconv.Atoi(in[1:])
		if err != nil {
			panic(err)
		}

		dial1 = (dial1 + val*dir) % 100
		if dial1 == 0 {
			zCnt1++
		}

		for val > 0 {
			dial2 = (dial2 + 1*dir) % 100
			val--
			if dial2 == 0 {
				zCnt2++
			}
		}
	}

	main.p(main.r, zCnt1)
	main.p(main.r, zCnt2)
}
