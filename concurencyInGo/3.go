package main

import (
	"fmt"
	"sync"
)

func main() {
	wg := sync.WaitGroup{}
	mu := sync.RWMutex{} // mutex для чтения и записи

	ops := 100
	storage := make(map[int]int, ops)
	wg.Add(ops)
	for i := 0; i < ops; i++ {
		go func(in int) {
			defer wg.Done()
			mu.Lock()
			defer mu.Unlock()
			storage[in] = in
		}(i)
	}

	wg.Add(ops)
	for i := 0; i < ops; i++ {
		go func(in int) {
			defer wg.Done()
			mu.RLock()
			defer mu.RUnlock()
			fmt.Println(storage[in])
		}(i)
	}
	wg.Wait()
}
