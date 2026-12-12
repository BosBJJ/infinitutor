package server

import (
	"strings"
	"testing"
)

func TestPreviewReadsSetsIntervalsAndEquations(t *testing.T) {
	for input, mustContain := range map[string]string{
		"x < -2 or x >= 3":      "≥",
		"(-inf, -2) U [3, inf)": "∪",
		"x != 1":                "≠",
		"(x-1)^2 + (y+2)^2 = 9": "=",
		"-2 <= x < 3":           "≤",
		"3, -1/2":               ",",
		"[-2, 3]":               "[",
	} {
		got := previewHTML(input)
		if got == "" || !strings.Contains(got, mustContain) {
			t.Errorf("preview of %q = %q, want something containing %q", input, got, mustContain)
		}
	}
}
