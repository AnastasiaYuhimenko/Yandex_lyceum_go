package main

import (
	"unicode"
)

func CheckOnlyASCII(s string) bool {
	for _, c := range s {
		if c > unicode.MaxASCII {
			return false
		}
	}
	return true
}
