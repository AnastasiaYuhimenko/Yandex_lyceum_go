package main

import (
	"fmt"
)

func main() {
	var name string
	fmt.Println("Введи своё имя:")
	fmt.Scanln(&name)

	var age int

	fmt.Println("Введи свой возраст:")
	fmt.Scanln(&age)

	var mark float64

	fmt.Println("Введи свой средний балл по любимому предмету")
	fmt.Scanln(&mark)

	secretNumber := 5675859574

	fmt.Printf(
		fmt.Sprintf(
			"Привет, я робот-предсказатель! Вижу, что тебе сейчас %d, а зовут тебя %s. Уникальное число твоего предсказания %d. А средняя оценка по твоему любимому предмету %f. Как я догадался? Пусть это останется секретом моего мастерства!",
			age,
			name,
			secretNumber,
			mark,
		),
	)

	fmt.Println()
}
