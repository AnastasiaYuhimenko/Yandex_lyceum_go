package main

import (
	"strings"
)

type Writer interface {
	Write(p []byte) int
}

type Reader interface {
	Read() []byte
}

type ReaderWriter interface {
	Writer
	Reader
}

type UpperReaderWriter struct {
	UpperString string
}

func (u UpperReaderWriter) Write(data []byte) int {
	u.UpperString = strings.ToUpper(string(data))
	return len(data)
}

func (u UpperReaderWriter) Read() []byte {
	return []byte(u.UpperString)
}
