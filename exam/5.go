package main

import "fmt"

func Tee[T any](in <-chan T) (out1 <-chan T, out2 <-chan T) {
	res0 := make(chan T, 1000)
	res1 := make(chan T, 1000)

	go func() {
		defer close(res0)
		defer close(res1)

		for v := range in {
			res0 <- v
			res1 <- v
		}
	}()

	return res0, res1
}

func main() {
	in := make(chan int, 4)
	in <- 10
	in <- 20
	in <- 30
	in <- 40
	close(in)

	o1, o2 := Tee(in)

	var a, b []int
	for v := range o1 {
		a = append(a, v)
	}
	for v := range o2 {
		b = append(b, v)
	}
	fmt.Println(a)
	fmt.Println(b)
}
