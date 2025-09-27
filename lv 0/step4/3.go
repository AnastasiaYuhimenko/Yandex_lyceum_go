package main

import (
	"fmt"
	"math"
)

func main() {
	var a float64
	var b float64

	fmt.Scanln(&a)
	fmt.Scanln(&b)

	res := math.Max(a, b)
	result := math.Round(res)
	fmt.Println(result)
}
