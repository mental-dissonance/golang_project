package main

import (
	"testing"
)

func TestIsPalindrome(t *testing.T) {
	// Таблица с тест-кейсами
	tests := []struct {
		text string
		want bool
	}{
		{"шалаш", true},
		{"аргентина манит негра", false},
		{"топот", true},
		{"привет", false},
	}

	for _, tt := range tests {
		t.Run(tt.text, func(t *testing.T) {
			got := IsPalindrome(tt.text)
			if got != tt.want {
				t.Errorf("IsPalindrome(%q) = %v; хотим %v", tt.text, got, tt.want)
			}
		})
	}
}
