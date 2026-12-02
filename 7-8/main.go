package main

import (
	"errors"
	"fmt"
	"jobflow/pkg"
)

func main() {
	tasks := make(map[string]pkg.Task)
	task, err := pkg.New("a", "Повторить Go", 2)
	if err != nil {
		fmt.Println("Ошибка ввода:", err)
		return
	}

	fmt.Println("Создать:", createTask(tasks, task) == nil)
	err = createTask(tasks, pkg.Task{ID: "a", Title: "Дубликат", Priority: 2})
	fmt.Println("Повторный ID - конфликт:", errors.Is(err, pkg.ErrConflict))

	saved, err := getTask(tasks, "a")
	fmt.Println("Старая запись сохранена:", err == nil && saved.Title == "Повторить Go")

	fmt.Println("Завершить:", completeTask(tasks, "a") == nil)
	fmt.Println("Повторное завершение:", completeTask(tasks, "a") == nil)
	saved, _ = getTask(tasks, "a")
	fmt.Println("Состояние Done:", saved.Done)

	err = updateTask(tasks, "z", "Несуществующая задача")
	fmt.Println("Неизвестный ID:", errors.Is(err, pkg.ErrNotFound))
}
