package main

import "testing"

func TestDeliteVovels(t *testing.T) {
	cases := []struct {
		value string
		want  string
	}{
		{
			value: "hello",
			want:  "hll",
		},
		{
			value: "gygygygygy",
			want:  "gygygygygy",
		},
		{
			value: "Good Bye!",
			want:  "Gd By!",
		},
		{
			value: "aeiou",
			want:  "",
		},
	}

	for _, tc := range cases {
		got := DeleteVowels(tc.value)
		if got != tc.want {
			t.Errorf("got(%s) != want(%s)", got, tc.want)
		}
	}
}
