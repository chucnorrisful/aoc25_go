package _5

import (
	"aoc25"
	"fmt"
	"image"
	"image/color"
	"math"
	"strconv"
	"strings"
)

type point2d struct {
	x, y int
}

func (pt1 *point2d) getArea(pt2 *point2d) int {
	return int(math.Abs(float64(pt1.x-pt2.x))+1) * int(math.Abs(float64(pt1.y-pt2.y))+1)
}

func getBounds(pt1, pt2 *point2d) (point2d, point2d) {
	xLim := point2d{pt1.x, pt2.x}
	yLim := point2d{pt1.y, pt2.y}

	if pt1.x > pt2.x {
		xLim.x, xLim.y = xLim.y, xLim.x
	}
	if pt1.y > pt2.y {
		yLim.x, yLim.y = yLim.y, yLim.x
	}

	return xLim, yLim
}

func d9() {
	input := main.readFileAsLines(9, 2)

	points := make([]*point2d, len(input))
	xLim := point2d{math.MaxInt, 0}
	yLim := point2d{math.MaxInt, 0}
	{

		for i, s := range input {
			raw := strings.Split(s, ",")
			x, _ := strconv.Atoi(raw[0])
			y, _ := strconv.Atoi(raw[1])

			if x < xLim.x {
				xLim.x = x
			}
			if y < yLim.y {
				yLim.x = y
			}
			if x > xLim.y {
				xLim.y = x
			}
			if y > yLim.y {
				yLim.y = y
			}
			points[i] = &point2d{x, y}
		}
	}
	fmt.Println(xLim, yLim)

	grid := make([][]int, xLim.y-xLim.x+1)
	for row := range grid {
		grid[row] = make([]int, yLim.y-yLim.x+1)
	}

	ptPrev := points[len(points)-1]
	for i, pt := range points {
		if i > 0 {
			ptPrev = points[i-1]
		}
		xBound, yBound := getBounds(pt, ptPrev)
		for x := 0; x < xBound.y-xLim.x; x++ {
			for y := yBound.x; y < yBound.y-yLim.x; y++ {
				grid[x][y] = 1
			}
		}
	}

	// paint the inside
	for x := 0; x <= xLim.y-xLim.x; x++ {
		isInside := false
		for y := 0; y <= yLim.y-yLim.x; y++ {
			if grid[x][y] == 1 {
				isInside = !isInside
				continue
			}
			if isInside {
				grid[x][y] = 2
			}
		}
	}

	im := image.NewRGBA(image.Rect(xLim.x, yLim.x, xLim.y, yLim.y))
	for x := 0; x <= xLim.y-xLim.x; x++ {
		for y := 0; y <= yLim.y-yLim.x; y++ {
			if grid[x][y] == 1 {
				im.Set(x, y, color.RGBA{R: 255, A: 255})
			} else if grid[x][y] == 2 {
				im.Set(x, y, color.RGBA{G: 255, A: 255})
			}
		}
	}

	main.writeToImg(im)

	largest := 0
	largestInnerRect := 0

	for i, pt1 := range points {
		for j, pt2 := range points {
			if i <= j {
				continue
			}

			area := pt1.getArea(pt2)
			if area > largest {
				largest = area
			}

			//check is inner: first idea: cannot contain any points inside its bounds
			xBound, yBound := getBounds(pt1, pt2)
			foundInnerCorner := false
			for _, pt3 := range points {
				if pt3.x > xBound.x && pt3.x < xBound.y &&
					pt3.y > yBound.x && pt3.y < yBound.y {
					foundInnerCorner = true
					break
				}
			}
			//and: all 4 corners must be colored

			if !foundInnerCorner && area > largestInnerRect {
				largestInnerRect = area
				main.p(main.d, pt1, pt2)
			}
		}
	}

	main.p(main.r, largest)
	main.p(main.r, largestInnerRect)
}
