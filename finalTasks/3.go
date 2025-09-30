package main

const (
	minPrice = 99.0
	maxPrice = 20000.0
)

func ApplyPriceLimits(price float64) float64 {
	switch {
	case price > maxPrice:
		return maxPrice
	case price < minPrice:
		return minPrice
	default:
		return price
	}
}
