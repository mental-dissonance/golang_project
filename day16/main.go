package main

import (
	"fmt"
	"sync"
	"time"
)

func calculateSquare(n int, results chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()

	time.Sleep(100 * time.Millisecond)

	results <- n * n
}

func main() {
	results := make(chan int)

	var wg sync.WaitGroup

	for i := 1; i <= 5; i++ {
		wg.Add(1)
		go calculateSquare(i, results, &wg)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	for res := range results {
		fmt.Println("Квадрат", res)
	}

	fmt.Println("Все вычисления завершены!")
}
