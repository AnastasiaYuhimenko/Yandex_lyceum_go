package main

import "testing"

func TestMultiply(t *testing.T) {
	cases := []struct {
		name   string
		values []int
		want   int
	}{
		{
			name:   "zero",
			values: []int{0, 1},
			want:   0,
		},
		{
			name:   "pos",
			values: []int{1, 2},
			want:   2,
		},
		{
			name:   "negative",
			values: []int{-1, -3},
			want:   3,
		},
	}

	for _, tc := range cases {

		t.Run(tc.name, func(t *testing.T) {
			got := Multiply(tc.values[0], tc.values[1])
			if got != tc.want {
				t.Errorf("no!")
			}
		})
	}
}
