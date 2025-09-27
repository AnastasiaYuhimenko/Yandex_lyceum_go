package main

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

func CountLengthAndBytes(first, second string) string {
	stringSum := strings.Join([]string{first, second}, "")
	bytesCount := utf8.RuneCountInString(stringSum)
	lenCount := len(stringSum)
	return fmt.Sprintf("Объединённая строка: %s. Количество байт: %d. Количество символов: %d.", stringSum, lenCount, bytesCount)
}
