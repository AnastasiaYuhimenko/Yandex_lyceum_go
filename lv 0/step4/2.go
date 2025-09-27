package main

import (
	"fmt"
	"math"
)

func main() {
	var x float64
	var y float64
	var z float64
	var m float64
	var n float64

	fmt.Scanln(&x)
	fmt.Scanln(&y)
	fmt.Scanln(&z)
	fmt.Scanln(&m)
	fmt.Scanln(&n)
	result := float64(5) * x * math.Sin(float64(2)*y) / (z + math.Pow(n, math.Log(m)))
	fmt.Println(result)
}
