package main

import "testing"

func TestSum(t *testing.T) {
	a := 1
	b := 2
	want := 3
	got := Sum(a, b)
	if got != want {
		t.Fail()
	}
}
