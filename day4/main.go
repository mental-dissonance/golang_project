package main

import (
	"fmt"
)

func divide(a, b float64) (float64, error) {

	if b == 0 {
		return 0, fmt.Errorf("деление на ноль")
	}

	return a / b, nil
}

func main() {

	defer fmt.Println("Калькулятор завершил работу")

	result, err := divide(10, 2)

	if err != nil {
		fmt.Println("Ошибка: ", err)
	} else {
		fmt.Println("Результат: ", result)
	}

	result, err = divide(5, 0)

	if err != nil {
		fmt.Println("Ошибка: ", err)
	} else {
		fmt.Println("Результат: ", result)
	}
}
