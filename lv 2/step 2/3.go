package main

import (
	"unicode"
)

func hasMinimumLength(password string, lenght int) bool {
	if len(password) >= lenght {
		return true
	}
	return false
}

func hasUpper(password string) bool {
	for _, letter := range password {
		if unicode.IsUpper(letter) {
			return true
		}
	}
	return false
}

func checkPassword(password string) bool {
	if hasUpper(password) && hasMinimumLength(password, 8) {
		return true
	}
	return false
}
