package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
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
			// Удаляем элемент из слайса
			tasks = append(tasks[:i], tasks[i+1:]...)

			w.WriteHeader(http.StatusNoContent) // 204
			return
		}
	}

	http.Error(w, "Задача с таким id не найдена", http.StatusNotFound) // 404
}

func main() {
	tasks = append(tasks, Task{ID: 1, Title: "Тренировка", Done: false})
	tasks = append(tasks, Task{ID: 2, Title: "Уборка", Done: false})
	tasks = append(tasks, Task{ID: 3, Title: "Прогулка", Done: false})

	mux := http.NewServeMux()

	mux.HandleFunc("/", helloHandler)
	mux.HandleFunc("/tasks", tasksHandler)
	mux.HandleFunc("PATCH /tasks/{id}", toggleTaskHandler)
	mux.HandleFunc("DELETE /tasks/{id}", deleteTaskHandler)

	srv := &http.Server{Addr: ":8080", Handler: mux, ReadTimeout: 5 * time.Second, WriteTimeout: 10 * time.Second}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		fmt.Println("Сервер запущен на 8080")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Println("Ошибка запуска сервера:", err)
		}
	}()

	<-ctx.Done()
	fmt.Println("Получен сигнал завершения, останавливаем сервер...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		fmt.Println("Ошибка при остановке:", err)
	}
	fmt.Println("Сервер успешно остановлен")
}
