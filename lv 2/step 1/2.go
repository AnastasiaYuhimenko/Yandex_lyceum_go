package main

import (
	"fmt"
)

func PrintFlightRow(raceNum, cityFrom, destination string, duration float64, numberStoyky, gate int, end bool) {
	if end {
		fmt.Printf("| %s | %s—%s | регистрация закончилась, проходите к гейту: %g | длительность полёта %.2f часа |", raceNum, cityFrom, destination, gate, duration)
	} else {
		fmt.Printf("| %s | %s—%s | %d регистрация продолжается |", raceNum, cityFrom, destination, numberStoyky)
	}
}
