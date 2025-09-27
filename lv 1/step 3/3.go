package main

import (
	"fmt"
)

func main() {
	var count int
	var total float64
	var sale int
	var cost float64
	fmt.Scanln(&count)
	fmt.Scanln(&sale)
	for _ = range count {
		fmt.Scanln(&cost)
		total += cost
	}
	total -= total * float64(sale) / 100
	fmt.Println(total)
}
