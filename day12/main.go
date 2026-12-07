package main

import (
	"fmt"
)

func IsPalindrome(s string) bool {
	str := []rune(s)
	left := 0
	right := len(str) - 1

	for left < right {
		if str[left] != str[right] {
			return false
		}

		left++
		right--
	}

	return true
}

func main() {
	text := "шалаш"

	result := IsPalindrome(text)

	fmt.Println(result)
}
