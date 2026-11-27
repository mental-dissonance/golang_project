package main

import "fmt"

type Task struct {
	ID    int
	Title string
	Done  bool
}

func main() {
	var tasks []Task
	var nextID int = 1

	for {
		var choise int
		fmt.Printf("To-do list\n1. Добавить\n2. Показать\n3. Сменить статус\n4. Выйти\n")
		fmt.Print("Выбор:")
		_, err := fmt.Scan(&choise)
		if err != nil {
			fmt.Println("Ошибка ввода:", err)
        	return
		}

		switch choise {
		case 1:
			fmt.Print("Описание задачи: ")		
			var title string
			_, err := fmt.Scan(&title)
			if err != nil {
				fmt.Println("Ошибка ввода:", err)
				return
			}

			tasks = append(tasks, Task{ID: nextID, Title: title, Done: false})
			nextID++
			fmt.Println("Задача добавлена!")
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
		case 4:
			fmt.Println("Выход из программы. До встречи!")
			return
		default:
			fmt.Println("Выбрано неверное значение")
		}
	}
}