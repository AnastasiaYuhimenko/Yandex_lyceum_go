package main

import (
	"fmt"
	"time"
)

func main() {
	var a string
	var b string

	fmt.Scanln(&a)
	fmt.Scanln(&b)

	a_parsed, err := time.Parse("2006-01-02", a)
	b_parsed, errr := time.Parse("2006-01-02", b)
	if err != nil {
		fmt.Println(err)
	}

	if errr != nil {
		fmt.Println(errr)
	}

	diff := a_parsed.Year() - b_parsed.Year()
	fmt.Println(diff, "years ago")
}
