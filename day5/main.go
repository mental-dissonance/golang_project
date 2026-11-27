package main

import (
	"fmt"
)

func main() {
	words := []string{"apple", "banana", "apple", "orange", "banana", "apple"}

	count := make(map[string]int)

	for _, i := range words {
        count[i]++

		// count, exist := count[i]

		// if !exist {
		// 	count[i] = 1
		// } else {
		// 	count[i]++
		// }
	}

	for word, total := range count {
		fmt.Printf("%s: %d\n", word, total)
	}
}
