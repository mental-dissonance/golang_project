package main

import "fmt"

type Account struct {
	ID      int
	Owner   string
	Balance float64
}

func (a *Account) Deposit(amount float64) {
	a.Balance += amount
	fmt.Printf("баланс после пополнения: %.2f\n", a.Balance)
}

func (a *Account) Withdraw(amount float64) error {
	if a.Balance < amount {
		return fmt.Errorf("на счете недостаточно средств")
	}

	a.Balance -= amount
	fmt.Printf("баланс после снятия средств: %.2f\n", a.Balance)
	return nil
}

func main() {
	acc := Account{ID: 1, Owner: "Артем", Balance: 1000.00}

	err := acc.Withdraw(1500.00)
	if err != nil {
		fmt.Printf("Ошибка: %v\n", err)
	} else {
		fmt.Println("Снятие прошло успешно!") // <- Добавили вывод при успехе
	}

	err = acc.Withdraw(500.00)
	if err != nil {
		fmt.Printf("Ошибка: %v\n", err)
	} else {
		fmt.Println("Снятие прошло успешно!") // <- Добавили вывод при успехе
	}

}
