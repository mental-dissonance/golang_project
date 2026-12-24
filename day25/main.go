package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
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

func panicHandler(w http.ResponseWriter, r *http.Request) {
	panic("тестовая паника!")
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		next.ServeHTTP(w, r)

		fmt.Printf("%s %s %v\n", r.Method, r.URL.Path, time.Since(start))
	})
}

func recoverMiddleware(next http.Handler) http.Handler {
	// Возвращаем новый обработчик, который получает w и r от сервера
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				fmt.Println("Паника перехвачена:", err)
				http.Error(w, "Внутренняя ошибка сервера", http.StatusInternalServerError)
			}
		}()

		// Передаём управление дальше (следующему middleware или роутеру)
		next.ServeHTTP(w, r)
	})
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func main() {
	addr := flag.String("addr", ":8080", "адрес сервера")
	dsnFlag := flag.String("dsn", "", "DSN для подключения к PostgreSQL")
	flag.Parse()

	dsn := *dsnFlag
	if dsn == "" {
		dsn = os.Getenv("DB_DSN")
	}
	if dsn == "" {
		log.Fatal("Не задан DSN: используйте -dsn или переменную окружения DB_DSN")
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
	mux.HandleFunc("/panic", panicHandler)
	mux.HandleFunc("PATCH /tasks/{id}", toggleTaskHandler)
	mux.HandleFunc("DELETE /tasks/{id}", deleteTaskHandler)

	handler := loggingMiddleware(recoverMiddleware(corsMiddleware(mux)))
	srv := &http.Server{Addr: *addr, Handler: handler, ReadTimeout: 5 * time.Second, WriteTimeout: 10 * time.Second}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		fmt.Println("Сервер запущен на порте ", *addr)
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
