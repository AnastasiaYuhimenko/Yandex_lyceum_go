package main

import (
	"errors"
)

func UnderLimit(nums []int, limit int, n int) ([]int, error) {
	if n < 0 {
		return nil, errors.New("n должно быть больше 0")
	}
	if nums == nil {
		return nil, errors.New("nil")
	}

	result := make([]int, 0)

	for _, price := range nums {
		if price < limit {
			result = append(result, price)
			if len(result) >= n {
				break
			}
		}
	}

	return result, nil
}
