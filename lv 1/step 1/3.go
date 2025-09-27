package main

import (
	"fmt"
	"math"
)

func main() {
	var rub int
	var cop int
	var cost int
	var rubPlus int
	fmt.Scan(&rub, &cop, &cost)
	if cop >= 100 {
		rubPlus += int(math.Floor(float64(cop / 100)))
		rub += rubPlus
		cop -= rubPlus * 100
	}
	if rub >= cost {
		fmt.Println("Сегодня будет вкусный кофе!")
		return
	}
	fmt.Println("Стоит подкопить")
}
