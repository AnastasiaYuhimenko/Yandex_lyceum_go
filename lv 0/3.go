package main

import (
	"fmt"
)

func main() {
	var name string
	fmt.Scanln(&name)

	var flatNum int
	fmt.Scanln(&flatNum)

	var secretPassword int
	fmt.Scanln(&secretPassword)

	var time float64
	fmt.Scanln(&time)

	fmt.Println(fmt.Sprintf("Привет, %s! Приглашаю тебя на соревнование по программированию, которое пройдёт, как всегда, в квартире %d. Оно будет длиться примерно %.6f часа. Не забудь секретный пароль для входа: %d", name, flatNum, time, secretPassword))
}
