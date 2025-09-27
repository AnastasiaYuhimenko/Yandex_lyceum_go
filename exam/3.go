package main

import (
	"sync"
)

type Job func() error

func RunAll(jobs []Job) error {
	var first error
	wg := sync.WaitGroup{}
	mu := sync.Mutex{}

	for _, job := range jobs {
		wg.Add(1)
		go func(j Job) {
			defer wg.Done()
			if j == nil {
				return
			}
			if err := j(); err != nil {
				mu.Lock()
				if first == nil {
					first = err
				}
				mu.Unlock()
			}
		}(job)
	}

	wg.Wait()
	return first
}
