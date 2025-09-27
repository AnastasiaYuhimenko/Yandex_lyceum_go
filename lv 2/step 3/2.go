package main

import (
	"errors"
)

var DivisionByZeroError = errors.New("division by zero is not allowed")

func Divide(a, b float64) (float64, error) {

	if b == 0 {
		return 0, DivisionByZeroError
	}
	return a / b, nil
}
