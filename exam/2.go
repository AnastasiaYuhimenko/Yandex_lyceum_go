package main

import (
	"strings"
)

func NormalizeSpaces(inpstr string) string {
	inp := strings.Fields(inpstr)
	return strings.Join(inp, " ")
}
