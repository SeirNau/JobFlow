package main

import (
	"fmt"
	"jobflow/pkg"
)

func createTask(tasks map[string]pkg.Task, task pkg.Task) error {
	if err := task.Validate(); err != nil {
		return fmt.Errorf("создать задачу %q: %w", task.ID, err)
	}
	if tasks == nil {
		return fmt.Errorf("создать задачу %q: %w: хранилище не инициализировано", task.ID, pkg.ErrInvalid)
	}
	if _, exists := tasks[task.ID]; exists {
		return fmt.Errorf("создать задачу %q: %w", task.ID, pkg.ErrConflict)
	}
	tasks[task.ID] = task
	return nil
}

func getTask(tasks map[string]pkg.Task, id string) (pkg.Task, error) {
	task, found := tasks[id]
	if !found {
		return pkg.Task{}, fmt.Errorf("получить задачу %q: %w", id, pkg.ErrNotFound)
	}
	return task, nil
}

func updateTask(tasks map[string]pkg.Task, id, title string) error {
	task, found := tasks[id]
	if !found {
		return fmt.Errorf("изменить задачу %q: %w", id, pkg.ErrNotFound)
	}

	task.Title = title
	if err := task.Validate(); err != nil {
		return fmt.Errorf("изменить задачу %q: %w", id, err)
	}
	tasks[id] = task
	return nil
}

func removeTask(tasks map[string]pkg.Task, id string) error {
	if _, found := tasks[id]; !found {
		return fmt.Errorf("удалить задачу %q: %w", id, pkg.ErrNotFound)
	}
	delete(tasks, id)
	return nil
}

func completeTask(tasks map[string]pkg.Task, id string) error {
	task, found := tasks[id]
	if !found {
		return fmt.Errorf("завершить задачу %q: %w", id, pkg.ErrNotFound)
	}
	task.Complete()
	tasks[id] = task
	return nil
}
