markdown
# 🐹 Go Cheat Sheet (Дни 1–8)

## 1. Базовая структура программы
```go
package main // Точка входа. Всегда package main для запуска.

import (
    "fmt"
    "math"
) // Импорт пакетов. Если импортируешь и не используешь — код не скомпилируется!

func main() {
    // Код программы
}
2. Переменные и типы данных
В Go строгая типизация. Нельзя сложить int и float64 без приведения.

go
// Объявление
var name string = "Артём" 
age := 25                 // Короткое объявление (только внутри функций!)
var price float64 = 10.5

// Нулевые значения (Zero values)
var i int     // 0
var s string  // ""
var b bool    // false

// Приведение типов (Type casting)
result := price * float64(age) // Обязательно явное приведение!
3. Вывод и ввод (fmt)
fmt.Println("Текст", 42) — выводит через пробел, добавляет перенос строки.

fmt.Printf("%s, %d, %.2f\n", "Текст", 42, 3.14) — форматированный вывод.

fmt.Scan(&choice) — ввод с клавиатуры (передаем адрес через &).

Основные спецификаторы для Printf:

%s — строка (string)

%d — целое число (int)

%f или %.2f — дробное число (float64, 2 знака после запятой)

%v — универсальный (для ошибок, интерфейсов)

%T — выводит ТИП переменной

4. Управляющие конструкции
Условия (if/else) — скобки вокруг условия НЕ нужны.

go
if age >= 18 {
    fmt.Println("Взрослый")
} else if age > 0 {
    fmt.Println("Ребенок")
} else {
    fmt.Println("Неверный возраст")
}
Циклы (for) — в Go нет while, есть только for.

go
// Классический
for i := 0; i < 5; i++ { ... }

// Аналог while
for age > 0 { ... }

// Бесконечный
for { ... }
Switch — не требует break (автоматически прерывается).

go
switch day {
case 1:
    fmt.Println("Пн")
case 2, 3:
    fmt.Println("Вт или Ср")
default:
    fmt.Println("Другой")
}
5. Функции и Ошибки
В Go нет try/catch. Ошибка — это обычное возвращаемое значение.

go
// Принимает 2 аргумента, возвращает результат и ошибку
func divide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, fmt.Errorf("деление на ноль") // Создание ошибки
    }
    return a / b, nil // nil = ошибки нет
}

// Вызов
res, err := divide(10, 2)
if err != nil {
    fmt.Println("Ошибка:", err)
}

// defer — выполнится в самом конце функции (даже если она упадет)
defer fmt.Println("Выход")
6. Слайсы и Map (коллекции)
Слайсы (динамические массивы):

go
nums := []int{1, 2, 3}      // Создание
nums = append(nums, 4, 5)   // Добавление
fmt.Println(len(nums))      // Длина
Map (словари/хэш-таблицы):

go
ages := make(map[string]int) // Создание
ages["Артём"] = 25           // Запись
age, exists := ages["Иван"]  // Чтение с проверкой (exists = false)
delete(ages, "Артём")        // Удаление
Итерация по ним (через range):

go
for index, value := range nums { ... }
for key, value := range ages { ... }
// Если индекс/ключ не нужен, ставим нижнее подчеркивание:
for _, v := range nums { ... }
7. Структуры и Методы (ООП)
Как таблицы в БД: структура — схема, экземпляр — строка.

go
type User struct {
    ID   int
    Name string
}

// Метод с указателем (МЕНЯЕТ оригинал)
func (u *User) ChangeName(newName string) {
    u.Name = newName
}

// Метод без указателя (работает с копией, только для чтения)
func (u User) GetGreeting() string {
    return "Привет, " + u.Name
}

func main() {
    user := User{ID: 1, Name: "Артём"}
    user.ChangeName("Иван") // Go сам передаст указатель
}
8. Интерфейсы (Полиморфизм)
Контракт: если у структуры есть все методы интерфейса — она его реализует (без слова implements).

go
type Shape interface {
    Area() float64
}

type Circle struct{ Radius float64 }
func (c Circle) Area() float64 { return 3.14 * c.Radius * c.Radius }

type Square struct{ Side float64 }
func (s Square) Area() float64 { return s.Side * s.Side }

func main() {
    // Можем положить разные структуры в один слайс интерфейсов
    shapes := []Shape{Circle{5}, Square{4}}
    for _, s := range shapes {
        fmt.Println(s.Area())
    }
}
9. Git (шпаргалка)
bash
git status              # Посмотреть, что изменилось
git add .               # Подготовить ВСЕ файлы к коммиту
git commit -m "текст"   # Сохранить версию
git push                # Отправить на GitHub
git log --oneline       # История коммитов
10. Команды Go
bash
go mod init <имя>       # Создать модуль (проект)
go run main.go          # Скомпилировать и запустить
go build                # Просто скомпилировать в бинарник
go fmt ./...            # Отформатировать код (стандарт Go)
text

***

**Пара советов, как пользоваться этой шпаргалкой:**
1. Не пытайся заучить её наизусть. Даже сеньоры гуглят синтаксис.
2. Когда садишься писать код, держи её открытой во второй вкладке VS Code.
3. Если забыл, как работает `range` — просто глянул, вспомнил, применил.

Сохрани её, и **погнали делать День 9 (продвинутые ошибки)**! Жду твой код с `errors.Is` и `interface{}`. 🚀