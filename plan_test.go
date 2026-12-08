package main

import (
	"strings"
	"testing"
)

func TestPlans(t *testing.T) {
	for i := 1; i <= 9; i++ {
		p := plan(i)
		if len(p) == 0 {
			t.Fatal(i)
		}
		for _, s := range p {
			if s.exe == "" || s.name == "" {
				t.Fatal(i)
			}
			if i != 5 && (s.exe == "dism.exe" || s.exe == "sfc.exe" || s.exe == "chkdsk.exe") {
				t.Fatal("deep scan outside deep repair")
			}
			if strings.Contains(strings.Join(s.args, " "), "-ExecutionPolicy") {
				t.Fatal("policy override")
			}
		}
	}
	if plan(5)[0].name != "Creating a restore point" {
		t.Fatal("restore point must precede repair")
	}
	if needsAdmin(6) || needsAdmin(4) {
		t.Fatal("diagnostics should not require admin")
	}
}

func TestRestoreProtection(t *testing.T) {
	if !needsAdmin(9) || len(plan(9)) != 1 {
		t.Fatal("restore action missing")
	}
	for _, id := range []int{5, 9} {
		code := strings.Join(plan(id)[0].args, " ")
		for _, token := range []string{"Get-ComputerRestorePoint", "DisableSR", "VSS", "swprv", "New restore point verified"} {
			if !strings.Contains(code, token) {
				t.Fatal(id, token)
			}
		}
		for _, token := range []string{"Set-Service", "Set-ExecutionPolicy", "SystemRestorePointCreationFrequency"} {
			if strings.Contains(code, token) {
				t.Fatal("unexpected policy change", token)
			}
		}
	}
}
