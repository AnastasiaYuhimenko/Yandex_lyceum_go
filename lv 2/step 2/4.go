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

func hasLowerCase(password string) bool {
	for _, letter := range password {
		if unicode.IsLower(letter) {
			return true
		}
	}
	return false
}

func ratePassword(password string) string {
	var count = 0
	if hasLowerCase(password) {
		count++
	}
	if hasUpper(password) {
		count++
	}
	if hasMinimumLength(password, 8) {
		count++
	}

	if count == 0 {
		return "Пароль недостаточно безопасен, придумайте новый"
	}
	if count == 1 {
		return "Слабый пароль"
	}
	if count == 2 {
		return "Средний пароль"
	}
	return "Сложный пароль"
}
