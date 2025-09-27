package main

import (
	"math"
)

func findDiscriminant(a, b, c float64) float64 {
	discriminant := math.Pow(b, 2) - 4.0*a*c

	return discriminant
}

func SquareRoots(a, b, c float64) (float64, float64) {
	discriminant := findDiscriminant(a, b, c)

	if discriminant < 0.0 {
		return 0, 0
	}
	discriminant = math.Sqrt(discriminant)
	if discriminant == 0.0 {
		x := -b / (2 * a)
		return x, x
	}
	x1 := (-b + discriminant) / (2 * a)
	x2 := (-b - discriminant) / (2 * a)
	return x1, x2
}
