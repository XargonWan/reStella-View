package main

import "testing"

func TestParseMouse(t *testing.T) {
	m, err := parseMouse("100:8/-4,100:2/0,200:0/16")
	if err != nil || m[100] != [2]int{10, -4} || m[200] != [2]int{0, 16} {
		t.Fatalf("%v %v", m, err)
	}
	if _, err := parseMouse("100:8"); err == nil {
		t.Fatal("move without dy accepted")
	}
	if names["MLEFT"] != btnMouseLeft || names["MRIGHT"] != btnMouseRight || buttonHooks[btnMouseLeft] == nil {
		t.Fatal("mouse buttons missing from -keys")
	}
}
