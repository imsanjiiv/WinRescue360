package main

import (
	"strings"
	"testing"
)

func TestResultMessages(t *testing.T) {
	for i := 1; i <= 9; i++ {
		title, _, flag := resultMessage(i, 1)
		if title != "Needs attention" || flag != 0x30 {
			t.Fatal(i, title)
		}
		title, body, _ := resultMessage(i, 0)
		if strings.Contains(strings.ToLower(title+body), "issue resolved") {
			t.Fatal("unverified resolution")
		}
	}
	title, _, _ := resultMessage(9, 0)
	if title != "Restore point created" {
		t.Fatal(title)
	}
}
