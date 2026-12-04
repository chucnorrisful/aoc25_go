package main

import (
	_6 "aoc25/26"
	"fmt"
	"time"
)

func main() {
	st := time.Now()
	defer func() {
		fmt.Printf("\n%v elapsed\n", time.Since(st))
	}()

	_6.D2()
	_6.D2_Mat()
}
