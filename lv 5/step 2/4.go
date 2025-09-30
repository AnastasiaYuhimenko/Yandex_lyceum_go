package main

import "slices"

func SortAndMerge(left, right []int) []int {
	slices.Sort(left)
	slices.Sort(right)
	res := make([]int, 0)
	c := 0
	for i := 0; i < min(len(left), len(right)); i++ {
		if left[i] < right[i] {
			res = append(res, left[i])
			res = append(res, right[i])
		} else {
			res = append(res, right[i])
			res = append(res, left[i])
		}
		c++
	}
	if len(left) < len(right) {
		for i := c; i < len(right); i++ {
			res = append(res, right[i])
		}
	} else if len(left) > len(right) {
		for i := c; i < len(right); i++ {
			res = append(res, left[i])
		}
	}
	return res
}
