package main

import (
	"fmt"
)

func main() {
	var inp string

	for i := 0; i < 5; i++ {
		fmt.Scanln(&inp)

		if inp == "Go" {
			fmt.Println("Go!")
		} else {
			fmt.Println("Я знаю только Go!")
		}
	}
}
