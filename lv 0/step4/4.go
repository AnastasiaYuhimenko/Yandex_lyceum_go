package main

import (
	"fmt"
	"time"
)

func main() {
	var timeInp string
	fmt.Scanln(&timeInp)
	timeParsed, error := time.Parse("2006-01-02/15:04:05", timeInp)
	fmt.Printf("Текущее время %d часов, %d минут. Ты точно не забыл про важные дела на сегодня?", timeParsed.Hour(), timeParsed.Minute())
	if error != nil {
		fmt.Println(error)
	}
}
