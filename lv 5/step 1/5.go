package main

import (
	"errors"
	"testing"
	"unicode/utf8"
)

var ErrInvalidUTF8 = errors.New("invalid utf8")

func GetUTFLength(input []byte) (int, error) {
	if !utf8.Valid(input) {
		return 0, ErrInvalidUTF8
	}

	return utf8.RuneCount(input), nil
}

func TestGetUtfLength(t *testing.T) {
	cases := []struct {
		value     []byte
		wantint   int
		wanterror error
	}{
		{
			value:     []byte{0xff},
			wantint:   0,
			wanterror: ErrInvalidUTF8,
		},
		{
			value:     []byte("😀"),
			wantint:   1,
			wanterror: nil,
		},
	}

	for _, tc := range cases {
		got, err := GetUTFLength(tc.value)
		if got != tc.wantint || err != tc.wanterror {
			t.Error("error")
		}
	}
}
