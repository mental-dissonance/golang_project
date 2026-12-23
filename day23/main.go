package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	_ "github.com/lib/pq"
)

var db *sql.DB

type Task struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Добро пожаловать в To-Do API!")
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {

	switch r.Method {
	case http.MethodGet:
		rows, err := db.Query("SELECT id, title, done FROM tasks ORDER BY id")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		tasks := []Task{}
		for rows.Next() {
			var t Task
			if err := rows.Scan(&t.ID, &t.Title, &t.Done); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			tasks = append(tasks, t)
		}
		if err := rows.Err(); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")

		json.NewEncoder(w).Encode(tasks)
	case http.MethodPost:
		var newTask Task

		err := json.NewDecoder(r.Body).Decode(&newTask)
		if err != nil {
			http.Error(w, "Неверный JSON", http.StatusBadRequest)
			return
		}

		if newTask.Title == "" {
			http.Error(w, "Нет названия задачи", http.StatusBadRequest) // 400
			return
		}

		err = db.QueryRow("INSERT INTO tasks (title, done) VALUES ($1, $2) RETURNING id", newTask.Title, newTask.Done).Scan(&newTask.ID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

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

	var task Task
	err = db.QueryRow("UPDATE tasks SET done = NOT done WHERE id = $1 RETURNING id, title, done", id).Scan(&task.ID, &task.Title, &task.Done)

	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "Задача с таким id не найдена", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	// дальше отдаём task в JSON с 200 OK
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(task)
}

func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr) // конвертируем строку в int
	if err != nil {
		http.Error(w, "ID не число", http.StatusBadRequest) // 400
		return
	}

	res, err := db.Exec("DELETE FROM tasks WHERE id = $1", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	n, err := res.RowsAffected()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if n == 0 {
		http.Error(w, "Задача с таким id не найдена", http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent) // 204
}

func main() {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		// Для обучения можно временно прописать строку прямо тут,
		// но НЕ коммить реальный пароль в публичный репозиторий!
		dsn = "host= port=5432 user= password= dbname= sslmode=disable"
	}

	var err error
	db, err = sql.Open("postgres", dsn)
	if err != nil {
		fmt.Println("Ошибка открытия БД:", err)
		return
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		fmt.Println("БД недоступна:", err)
		return
	}
	fmt.Println("Подключение к PostgreSQL установлено")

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
