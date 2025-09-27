package main

func findMin(array [10]int) int {
	min := array[0]
	for _, v := range array {
		if v < min {
			min = v
		}
	}
	return min
}

func findMax(array [10]int) int {
	max := array[0]
	for _, v := range array {
		if v > max {
			max = v
		}
	}
	return max
}

func FindMinMaxInArray(array [10]int) (int, int) {
	return findMax(array), findMin(array)
}
