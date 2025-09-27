package main

import (
	"fmt"
	"sort"
	"strings"
)

func getTopWords(wordMap map[string]int, n int) []string {
	words := make([]string, 0, len(wordMap))

	for word := range wordMap {
		words = append(words, word)
	}

	sort.Slice(words, func(i, j int) bool {
		return wordMap[words[i]] > wordMap[words[j]]
	})

	if n > len(words) {
		n = len(words)
	}
	return words[:n]
}

func AnalyzeText(text string) {
	text = strings.ToLower(text)
	splitFunc := func(r rune) bool {
		return r == ' ' || r == ',' || r == '.' || r == '!' || r == '?'
	}
	splitedtext := strings.FieldsFunc(text, splitFunc)
	words := make([]string, 0)
	for _, word := range splitedtext {
		if word != "" {
			words = append(words, word)
		}
	}
	splitedtext = words
	repeat := make(map[string]int)
	for _, word := range words {
		repeat[word] += 1
	}
	maxCount := 0
	maxword := ""
	for key, val := range repeat {
		if maxCount < val {
			maxCount = val
			maxword = key
		}

	}
	fmt.Printf("Количество слов: %d\n", len(splitedtext))
	fmt.Printf("Количество уникальных слов: %d\n", len(repeat))
	fmt.Printf("Самое часто встречающееся слово: \"%s\" (встречается %d раз)\n", maxword, maxCount)
	fmt.Println("Топ-5 самых часто встречающихся слов:")
	topWords := getTopWords(repeat, 5)
	for _, word := range topWords {
		fmt.Printf("\"%s\": %d раз\n", word, repeat[word])
	}
}
