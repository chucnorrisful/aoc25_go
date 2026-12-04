package _6

import "aoc25/helpers"

func D3() {
	inp := helpers.ReadFileAsLines(3, 1)

	//inp = []string{
	//	"#.###",
	//	".##.#",
	//	"##.##",
	//	".#.#.",
	//	".##.#",
	//}

	forest := make([][]bool, len(inp))

	for i, line := range inp {
		forest[i] = make([]bool, len(line))
		for j, char := range line {
			forest[i][j] = char != '.'
		}
	}

	agg := 0
	agg2 := 0
	for size := len(forest[0]) - 1; size > 0; size-- {
		for i := 0; i < len(forest)-size; i++ {
			for j := 0; j < len(forest[0])-size; j++ {
				if forest[i][j] && forest[i+size][j] && forest[i][j+size] && forest[i+size][j+size] {
					agg++
				}
				//find starts
				for k := 0; k < size; k++ {
					if forest[i][j+k] &&
						forest[i+k][j+size] &&
						forest[i+size][j+size-k] &&
						forest[i+size-k][j] {
						agg2++
					}
				}

			}
		}
	}

	helpers.P(helpers.R, agg)
	helpers.P(helpers.R, agg2)
}
