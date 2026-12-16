package main

import (
	"fmt"
	"sync"
	"time"
)

var counter int = 0
var mu sync.Mutex

func increment(wg *sync.WaitGroup) {
	defer wg.Done()
	mu.Lock()
	defer mu.Unlock()

	time.Sleep(1 * time.Millisecond)

	counter++
}

func fetchData(ch chan<- string) {
	time.Sleep(1 * time.Second)
	ch <- "Данные получены"
}

func main() {
	var wg sync.WaitGroup

	for i := 1; i <= 100; i++ {
		wg.Add(1)
		go increment(&wg)
	}

	wg.Wait()

	fmt.Println(counter)

	ch := make(chan string)
	go fetchData(ch)
	select {
	case msg := <-ch:
		fmt.Println(msg)
	case <-time.After(500 * time.Millisecond):
		fmt.Println("Таймаут ожидания")
	}
}
