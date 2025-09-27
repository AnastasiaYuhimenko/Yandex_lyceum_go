package main

import (
	"fmt"
)

func main() {
	var znak string
	var temp int

	fmt.Scanln(&znak, &temp)

	if znak == "+" && temp > 20 {
		fmt.Println("Стоит надеть майку и шорты")
		return
	}
	if znak == "+" && temp >= 10 {
		fmt.Println("Стоит надеть штаны и кофту")
		return
	}
	if znak == "-" && temp > 5 {
		fmt.Println("Стоит надеть зимнюю куртку")
		return
	}
	fmt.Println("Стоит надеть куртку")

}
