package main

import (
	"fmt"
	"math"
)

func main() {
	var a float64
	fmt.Scanln(&a)
	if a >= 0 {
		fmt.Printf("%.3f\n", math.Sqrt(a))
		return
	}
	fmt.Println(-1)
}
