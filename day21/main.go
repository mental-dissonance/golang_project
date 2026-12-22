package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

func slowOperation(ctx context.Context) (string, error) {
	select {
	case <-time.After(2 * time.Second):
		return "Операция завершена успешно", nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func scenarioTimeout() {
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	res, err := slowOperation(ctx)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			fmt.Printf("Сценарий 1: Ошибка — %s (таймаут!)\n", err)
		} else {
			fmt.Printf("Сценарий 1: Ошибка — %s\n", err)
		}
		return
	}
	fmt.Println("Сценарий 1:", res)
}

func scenarioSuccess() {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	res, err := slowOperation(ctx)
	if err != nil {
		fmt.Printf("Сценарий 2: Ошибка — %s\n", err)
		return
	}
	fmt.Printf("Сценарий 2: Успех — %s\n", res)
}

func scenarioCancel() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Запускаем отмену через 500 мс в отдельной горутине
	go func() {
		time.Sleep(500 * time.Millisecond)
		cancel() // вручную отменяем операцию
	}()

	res, err := slowOperation(ctx)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			fmt.Printf("Сценарий 3: Ошибка — %s (отменили вручную)\n", err)
		} else {
			fmt.Printf("Сценарий 3: Ошибка — %s\n", err)
		}
		return
	}
	fmt.Println("Сценарий 3:", res)
}

func main() {
	scenarioTimeout()
	scenarioSuccess()
	scenarioCancel()
}
