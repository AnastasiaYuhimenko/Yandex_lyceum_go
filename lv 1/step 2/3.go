package main

import (
	"fmt"
)

func main() {
	var a string
	var b string

	fmt.Scanln(&a)
	fmt.Scanln(&b)

	if a == b {
		fmt.Println("Ничья")
		return
	} else if (a == "камень" && b == "ножницы") || (a == "ножницы" && b == "бумага") || (a == "бумага" && b == "камень") {
		fmt.Println("Первый игрок победил")
		return
	}
	fmt.Println("Второй игрок победил")
}
