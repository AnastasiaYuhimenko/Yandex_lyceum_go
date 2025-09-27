package main

import "fmt"

func GoOrNot(s string) {
	if s == "Go" {
		fmt.Println("Go!")
	} else {
		fmt.Println("Я знаю только Go!")
	}
}
