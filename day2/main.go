package main

import (
	"fmt"
)

func main() {
	var buyer = "Артем"        // Покупатель
	var price float64 = 120.50 // Цена
	var quant int = 5          // Количество

	var summa float64 = price * float64(quant)

	fmt.Printf("Покупатель: %s\n", buyer)
	fmt.Printf("Цена за 1 шт: %.2f\n", price)
	fmt.Printf("Количество: %d\n", quant)
	fmt.Printf("Итого к оплате: %.2f\n", summa)
}
