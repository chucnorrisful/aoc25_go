package main

import (
	_6 "aoc25/26"
	"testing"
)

func BenchmarkD2(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_6.D2()
	}
}

func BenchmarkD2_Mat(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_6.D2_Mat()
	}
}
