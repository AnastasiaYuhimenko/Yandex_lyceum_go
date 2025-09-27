package main

import (
	"fmt"
)

func main() {
	var word string
	fmt.Scanln(&word)
	for _, letter := range word {
		if letter == 'а' || letter == 'о' {
			continue
		}
		fmt.Printf("%c", letter)
	}
}
