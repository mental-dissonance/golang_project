package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Config struct {
	AppName string `json:"app-name"`
	Port    int    `json:"port"`
	Debug   bool   `json:"debug"`
}

func main() {
	config := Config{AppName: "MyAwesomeApp", Port: 8080, Debug: true}

	// Создание json
	data, err := json.MarshalIndent(config, "", " ")
	if err != nil {
		fmt.Println("Ошибка:", err)
	} else {
		err = os.WriteFile("config.json", data, 0644)
		if err != nil {
			fmt.Println("Ошибка:", err)
		} else {
			fmt.Println("Файл успешно создан")
			fmt.Println(string(data))
		}
	}

	// Чтение из json
	var loadedConfig Config

	data, err = os.ReadFile("config.json")
	if err != nil {
		fmt.Println("Ошибка чтения:", err)
	} else {
		fmt.Println("Файл успешно прочитан")

		err = json.Unmarshal(data, &loadedConfig)
		if err != nil {
			fmt.Println("Ошибка:", err)
		} else {
			fmt.Println("Приложение: ", loadedConfig.AppName)
			fmt.Println("Порт: ", loadedConfig.Port)
		}
	}
}
