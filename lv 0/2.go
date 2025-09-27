package main

import (
	"fmt"
)

func main() {
	var inp string
	fmt.Scanln(&inp)
	fmt.Println(fmt.Sprintf("А ещё я люблю %s!", inp))
}
