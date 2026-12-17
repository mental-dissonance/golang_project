package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Task struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

var tasks []Task

func helloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Добро пожаловать в To-Do API!")
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		w.Header().Set("Content-Type", "application/json")

		json.NewEncoder(w).Encode(tasks)
	} else {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
	}
}

func main() {
	tasks = append(tasks, Task{ID: 1, Title: "Тренировка", Done: false})
	tasks = append(tasks, Task{ID: 2, Title: "Уборка", Done: false})
	tasks = append(tasks, Task{ID: 3, Title: "Прогулка", Done: false})

	http.HandleFunc("/", helloHandler)
	http.HandleFunc("/tasks", tasksHandler)

	fmt.Println("Сервер запущен на 8080")

	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println("Ошибка запуска сервера:", err)
	}
}
