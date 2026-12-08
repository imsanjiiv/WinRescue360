package main

import "testing"

func TestNormalizeLog(t *testing.T) {
	for _, v := range []string{"a\rb\n", "a\r\nb\n", "a\nb\r"} {
		if got := normalizeLog(v); got != "a\r\nb\r\n" {
			t.Fatalf("bad log: %q", got)
		}
	}
}
