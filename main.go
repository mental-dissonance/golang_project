package main

import (
	"fmt"
	"runtime"
)

func main() {
	name := "Artem" // Name
	version := runtime.Version()

	fmt.Printf("Привет, %s!\n", name)
	fmt.Printf("Ты запускаешь Go версии: %s\n", version)
	fmt.Printf("Поехали учиться")
}
