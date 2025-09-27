package main

import (
	"fmt"
	"strings"
)

func main() {
	var count int
	var word string
	var text string
	var res int
	fmt.Scanln(&count)
	fmt.Scanln(&word)
	word = strings.ToLower(word)
	for i := 0; i < count; i++ {
		fmt.Scan(&text)
		text = strings.ToLower(text)
		if text == word {
			res++
		}
	}
	fmt.Println(res)
}
