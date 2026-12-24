package main

import "testing"

func TestParseTrace(t *testing.T) {
	if err := parseTrace("10-20:C00000-C0FFFF"); err != nil || traceFrom != 10 || traceTo != 20 || traceLo != 0xC00000 || traceHi != 0xC0FFFF {
		t.Fatalf("%v %d %d %X %X", err, traceFrom, traceTo, traceLo, traceHi)
	}
	if parseTrace("20-10") == nil {
		t.Fatal("reversed window accepted")
	}
}
