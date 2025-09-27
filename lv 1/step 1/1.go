package main

import (
	"fmt"
)

func main() {
	var inp string
	fmt.Scanln(&inp)

	if inp == "Go" {
		fmt.Println("Go!")
		return
	}
	fmt.Println("Я знаю только Go!")
}
