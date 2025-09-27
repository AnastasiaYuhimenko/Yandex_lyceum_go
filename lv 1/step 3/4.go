package main

import (
	"fmt"
)

func main() {
	var word string
	for {
		fmt.Scanln(&word)
		if word != "черный" && word != "белый" && word != "да" && word != "нет" {
			fmt.Println("Игра продолжается")
			continue
		}
		break
	}
	fmt.Println("Поражение")
}
