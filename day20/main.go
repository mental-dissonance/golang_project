package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

type Task struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

var tasks []Task
var nextID = 4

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

		newTask.ID = nextID
		nextID++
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

func toggleTaskHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr) // конвертируем строку в int
	if err != nil {
		http.Error(w, "ID не число", http.StatusBadRequest) // 400
		return
	}

	for i := range tasks {
		if tasks[i].ID == id {
			tasks[i].Done = !tasks[i].Done

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK) // 200

			json.NewEncoder(w).Encode(tasks[i])
			return
		}
	}

	http.Error(w, "Задача с таким id не найдена", http.StatusNotFound) // 404
}

func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr) // конвертируем строку в int
	if err != nil {
		http.Error(w, "ID не число", http.StatusBadRequest) // 400
		return
	}

	for i := range tasks {
		if tasks[i].ID == id {
			tasks = append(tasks[:i], tasks[i+1:]...)

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNoContent) // 204

			json.NewEncoder(w).Encode(tasks[i])
			return
		}
	}

	http.Error(w, "Задача с таким id не найдена", http.StatusNotFound) // 404
}

func main() {
	tasks = append(tasks, Task{ID: 1, Title: "Тренировка", Done: false})
	tasks = append(tasks, Task{ID: 2, Title: "Уборка", Done: false})
	tasks = append(tasks, Task{ID: 3, Title: "Прогулка", Done: false})

	http.HandleFunc("/", helloHandler)
	http.HandleFunc("/tasks", tasksHandler)
	http.HandleFunc("PATCH /tasks/{id}", toggleTaskHandler)
	http.HandleFunc("DELETE /tasks/{id}", deleteTaskHandler)

	fmt.Println("Сервер запущен на 8080")

	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println("Ошибка запуска сервера:", err)
	}
}
