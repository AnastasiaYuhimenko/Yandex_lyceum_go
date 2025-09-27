package main

import (
	"math"
)

func FindMaxKey(m map[int]int) int {
	maxi := math.Inf(-1)
	for key, _ := range m {
		if float64(key) > maxi {
			maxi = float64(key)
		}
	}
	return int(maxi)
}
