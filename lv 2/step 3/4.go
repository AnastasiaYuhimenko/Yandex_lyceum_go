package main

import (
	"fmt"
	"strings"
)

func CheckLetters(text string) string {
	count := strings.Count(text, "е")
	if count > 0 {
		return fmt.Sprintf("Количество возможных ошибок: %d, перепроверьте текст", count)
	}
	return fmt.Sprintf("Текст готов к публикации!")
}
