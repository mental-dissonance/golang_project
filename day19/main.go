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

	switch r.Method {
	case http.MethodGet:
		w.Header().Set("Content-Type", "application/json")

		json.NewEncoder(w).Encode(tasks)
	case http.MethodPost:
		var newTask Task

		err := json.NewDecoder(r.Body).Decode(&newTask)
		if err != nil {
			http.Error(w, "Неверный JSON", http.StatusBadRequest) // 400
			return
		}

		if newTask.Title == "" {
			http.Error(w, "Нет названия задачи", http.StatusBadRequest) // 400
			return
		}

		newTask.ID = len(tasks) + 1
		//newTask.Done = false
		// Закоментил так как может быть желание добавить уже выполненую задачу

		tasks = append(tasks, newTask)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated) // 201
		json.NewEncoder(w).Encode(newTask)

	default:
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
