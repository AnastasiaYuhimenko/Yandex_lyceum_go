package main

import (
	"fmt"
)

func printPrice(cost int, name string) {
	fmt.Printf("%s будет стоить %d рублей", name, cost)
}

func BuyFries(size string) {
	if size == "S" {
		printPrice(49, "Картошка фри")
	} else if size == "M" {
		printPrice(89, "Картошка фри")
	} else if size == "L" {
		printPrice(99, "Картошка фри")
	} else {
		fmt.Println("Некорректный размер")
	}
}

func BuyCola(size string) {
	if size == "S" {
		printPrice(99, "Кола")
	} else if size == "M" {
		printPrice(119, "Кола")
	} else if size == "L" {
		printPrice(139, "Кола")
	} else {
		fmt.Println("Некорректный размер")
	}
}
