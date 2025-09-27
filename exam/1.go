package main

import (
	"unicode"
)

func IsValidSlug(inpstr string) bool {
	if len(inpstr) < 1 || len(inpstr) > 64 {
		return false
	}

	if inpstr[0] == '-' || inpstr[len(inpstr)-1] == '-' {
		return false
	}

	preddef := false
	for _, ch := range inpstr {
		if unicode.IsDigit(ch) {
			preddef = false
			continue
		}
		if unicode.IsLetter(ch) {
			if ch < 'a' || ch > 'z' {
				return false
			}
			preddef = false
			continue
		}
		if ch == '-' {
			if preddef {
				return false
			}
			preddef = true
			continue
		}
		return false
	}

	return true
}
