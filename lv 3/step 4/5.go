package main

import "unicode/utf8"

func DeleteLongKeys(m map[string]int) map[string]int {
	res := make(map[string]int)
	for key, value := range m {
		if utf8.RuneCountInString(key) >= 6 {
			res[key] = value
		}
	}
	return res
}
