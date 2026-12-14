package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

type Task struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

// Загрузка из файла
func loadTasks() []Task {
	var loadedTasks []Task

	data, err := os.ReadFile("tasks.json")
	if err != nil {
		// 1. Проверяем, является ли ошибка отсутствием файла
		if errors.Is(err, os.ErrNotExist) {
			// Это не ошибка, это просто первый запуск. Возвращаем пустой список.
			return []Task{}
		}

		// 2. Если это КАКАЯ-ТО ДРУГАЯ ошибка (например, нет прав на чтение)
		fmt.Println("Ошибка чтения:", err)
		return []Task{}
	}

	// 3. Сюда мы попадаем, только если файл успешно прочитан.
	// Обрати внимание: мы убрали блок else, так как выше стоят return!
	err = json.Unmarshal(data, &loadedTasks)
	if err != nil {
		fmt.Println("Ошибка парсинга JSON:", err)
		return []Task{}
	}

	fmt.Println("Список задач успешно загружен из файла")
	return loadedTasks
}

// Сохранение в файл
func saveTasks(tasks []Task) {
	data, err := json.MarshalIndent(tasks, "", " ")
	if err != nil {
		fmt.Println("Ошибка:", err)
	} else {
		err = os.WriteFile("tasks.json", data, 0644)
		if err != nil {
			fmt.Println("Ошибка:", err)
		}
	}
}

// Найти id
func setID(tasks []Task) int {
	if len(tasks) == 0 {
		return 1
	}

	var max int = 1

	for i := range tasks {
		if tasks[i].ID > max {
			max = tasks[i].ID
		}
	}

	return max + 1
}

func main() {
	tasks := loadTasks()

	for {
		var choice int
		fmt.Printf("To-do list\n1. Добавить\n2. Показать\n3. Сменить статус\n4. Выйти\n")
		fmt.Print("Выбор:")
		_, err := fmt.Scan(&choice)
		if err != nil {
			fmt.Println("Ошибка ввода:", err)
			return
		}

		switch choice {
		case 1:
			fmt.Print("Описание задачи: ")
			var title string
			_, err := fmt.Scan(&title)
			if err != nil {
				fmt.Println("Ошибка ввода:", err)
				return
			}
			var nextID int = setID(tasks)
			tasks = append(tasks, Task{ID: nextID, Title: title, Done: false})
			saveTasks(tasks)
		case 2:
			if len(tasks) == 0 {
				fmt.Println("Список задач пока что пуст!")
			} else {
				for _, v := range tasks {
					stringDone := "Не выполнена"
					if v.Done {
						stringDone = "Выполнена"
					}

					fmt.Printf("ID: %d | Описание: %s | Состояние: %s\n", v.ID, v.Title, stringDone)
				}
			}
		case 3:
			fmt.Print("ID задачи: ")
			var selectID int
			_, err := fmt.Scan(&selectID)
			if err != nil {
				fmt.Println("Ошибка ввода:", err)
				return
			}

			// Флаг, чтобы понять, нашли мы задачу или нет
			found := false

			for i := range tasks {
				if tasks[i].ID == selectID {
					// Меняем значение по индексу!
					tasks[i].Done = !tasks[i].Done
					found = true
					fmt.Printf("Задача #%d успешно обновлена!\n", selectID)
					break // Задача найдена, дальше цикл крутить не нужно
				}
			}

			// Если цикл закончился, а флаг так и остался false — значит ID неверный
			if !found {
				fmt.Println("Задача с таким ID не найдена.")
			}
			saveTasks(tasks)
		case 4:
			saveTasks(tasks)
			fmt.Println("Задачи успешно сохранены")
			fmt.Println("Выход из программы. До встречи!")
			return
		default:
			fmt.Println("Выбрано неверное значение")
		}
	}
}
