package main

import (
	"errors"
	"fmt"
)

var ErrUserNotFound = errors.New("пользователь не найден")

func FindUser(id int) (string, error) {
	// if id == 1 {
	// 	return "Артем", nil
	// } else {
	// 	return "", fmt.Errorf("поиск пользователя с id %d: %w", id, ErrUserNotFound)
	// }

	if id == 1 {
		return "Артем", nil
	}
	// Если дошли сюда, значит id != 1
	return "", fmt.Errorf("поиск пользователя с id %d: %w", id, ErrUserNotFound)
}

func main() {
	result, err := FindUser(1)

	if err != nil {
		fmt.Printf("Ошибка: %s\n", err)
		if errors.Is(err, ErrUserNotFound) {
			fmt.Printf("Поймали ошибку: %s\n", ErrUserNotFound)
		}
	} else {
		fmt.Printf("Найден пользователь: %s\n", result)
	}

	result, err = FindUser(2)

	if err != nil {
		fmt.Printf("Ошибка: %s\n", err)
		if errors.Is(err, ErrUserNotFound) {
			fmt.Printf("Поймали ошибку: %s\n", ErrUserNotFound)
		}
	} else {
		fmt.Printf("Найден пользователь: %s\n", result)
	}

	var data interface{} = 42

	fmt.Printf("%v, тип: %T\n", data, data)
}
