package main

import (
	"fmt"
)

func main() {
	var a string
	var b string

	fmt.Scanln(&a)
	fmt.Scanln(&b)

	if len(a) >= 8 && len(b) >= 8 {
		fmt.Println("Оба пароля надёжные")
		return
	}
	if len(a) < 8 && len(b) < 8 {
		fmt.Println("Оба пароля ненадёжные")
		return
	}
	if len(a) >= 8 && len(b) < 8 {
		fmt.Println("Только первый пароль надёжный")
		return
	}
	fmt.Println("Только второй пароль надёжный")
}
