package main

import (
	"fmt"
	"sync"
	"time"
)

func downloadFile(url string, wg *sync.WaitGroup) {
	defer wg.Done()

	fmt.Printf("Начинаю скачивание: <%s>\n", url)

	time.Sleep(1 * time.Second)

	fmt.Printf("Файл скачан <%s>\n", url)
}

func main() {
	var wg sync.WaitGroup

	urls := []string{"https://www.google.com/", "https://github.com/", "https://chat.deepseek.com/", "https://www.ozon.ru/"}

	for _, url := range urls {
		wg.Add(1)
		go downloadFile(url, &wg)
	}

	wg.Wait()
	fmt.Println("Все файлы успешно загружены!")
}
