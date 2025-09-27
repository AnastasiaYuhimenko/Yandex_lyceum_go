package main

import (
	"fmt"
)

func main() {
	var a int
	fmt.Scanln(&a)

	if a == 0 {
		fmt.Println("Число 0")
		return
	}
	if -10 < a && a < 10 {
		fmt.Println("Число однозначное")
		return
	}
	if a%2 == 0 {
		fmt.Println("Число чётное")
		return
	}
	if a > 0 {
		fmt.Println("Число положительное")
		return
	}
	fmt.Println("Число красивое")

}
