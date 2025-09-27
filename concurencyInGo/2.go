package main

import (
	"fmt"
	"sync"
)

func main() {
	writers := 10000
	storage := make(map[int]int, writers)

	wg := sync.WaitGroup{}
	mu := sync.Mutex{} //взаимоисключающая блокировка
	wg.Add(writers)
	for i := 0; i < writers; i++ {
		go func(in int) {
			defer wg.Done()

			mu.Lock() // операции не должны пересекаться
			defer mu.Unlock()

			storage[in] = in
		}(i)
	}
	wg.Wait()

	fmt.Println(storage)
}
