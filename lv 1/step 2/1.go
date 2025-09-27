package main

import (
	"fmt"
)

func main() {
	var a float64
	var b float64
	var c float64

	fmt.Scanln(&a, &b, &c)

	if a == b && b == c {
		fmt.Println("Максимальное равенство")
		return
	}
	fmt.Println("Не равны")
}
