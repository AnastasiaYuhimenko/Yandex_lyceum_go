package main

import (
	"context"
	"net/http"
	"time"
)

type StatusResult struct {
	URL  string
	Code int
	Err  error
}

func FetchStatuses(urls []string, concurrency int, timeout time.Duration) []StatusResult {
	res := make([]StatusResult, len(urls))
	a := make(chan struct{}, concurrency)

	for i, url := range urls {
		a <- struct{}{}
		go func(i int, url string) {
			defer func() { <-a }()
			ctx, cancel := context.WithTimeout(context.Background(), timeout)
			defer cancel()

			req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
			if err != nil {
				res[i] = StatusResult{URL: url, Code: 0, Err: err}
				return
			}

			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				res[i] = StatusResult{URL: url, Code: 0, Err: err}
				return
			}
			defer resp.Body.Close()

			res[i] = StatusResult{URL: url, Code: resp.StatusCode, Err: nil}
		}(i, url)
	}

	for i := 0; i < cap(a); i++ {
		a <- struct{}{}
	}

	return res
}
