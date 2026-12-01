package main

import (
	"fmt"
	"os"
)

func main() {
	data := []byte("Go — это круто!\nФайлы мы теперь умеем читать и писать.")
	// 0644 — это права доступа (Unix), как в Linux. Означает: владелец читает и пишет, остальные только читают.
	err := os.WriteFile("test.txt", data, 0644)
	if err != nil {
		fmt.Println("Ошибка записи:", err)
	} else {
		fmt.Println("Текст успешно записан в файл!")
	}

	data, err = os.ReadFile("test.txt")

	if err != nil {
		fmt.Println("Ошибка чтения:", err)
	} else {
		fmt.Println("Прочитано из файла:")
		fmt.Println(string(data))
	}
}
