package main

import (
	"fmt"
)

func main() {
	var mark float64
	var count int

	fmt.Scanln(&count)

	for _ = range count {
		fmt.Scanln(&mark)

		if mark >= 90 && mark <= 100 {
			fmt.Println("5")
			continue
		}
		if mark >= 75 && mark < 90 {
			fmt.Println("4")
			continue
		}
		if mark >= 50 && mark < 75 {
			fmt.Println("3")
			continue
		}
		if mark >= 0 && mark < 50 {
			fmt.Println("2")
			continue
		}
		fmt.Println("Неверный балл")

	}
}
