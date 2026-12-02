package main

import (
	"errors"
	"jobflow/pkg"
	"testing"
)

func TestDuplicatePreservesOldTask(t *testing.T) {
	tasks := make(map[string]pkg.Task)
	if err := createTask(tasks, pkg.Task{ID: "a", Title: "Чай", Priority: 2}); err != nil {
		t.Fatal(err)
	}
	err := createTask(tasks, pkg.Task{ID: "a", Title: "Затереть", Priority: 2})
	if !errors.Is(err, pkg.ErrConflict) {
		t.Fatalf("ждали ErrConflict, получили %v", err)
	}
	got, _ := getTask(tasks, "a")
	if got.Title != "Чай" {
		t.Fatalf("дубликат изменил старую задачу: %+v", got)
	}
}

func TestUnknownUpdateDoesNotCreate(t *testing.T) {
	tasks := make(map[string]pkg.Task)
	err := updateTask(tasks, "z", "Новая")
	if !errors.Is(err, pkg.ErrNotFound) || len(tasks) != 0 {
		t.Fatalf("ждали ErrNotFound и пустую map; ошибка %v, количество %d", err, len(tasks))
	}
}

func TestInvalidUpdatePreservesOldTask(t *testing.T) {
	tasks := make(map[string]pkg.Task)
	_ = createTask(tasks, pkg.Task{ID: "a", Title: "Чай", Priority: 2})
	err := updateTask(tasks, "a", "   ")
	got, _ := getTask(tasks, "a")
	if !errors.Is(err, pkg.ErrInvalid) || got.Title != "Чай" {
		t.Fatalf("ждали ErrInvalid и прежнее название; ошибка %v, задача %+v", err, got)
	}
}

func TestRemoveDoesNotDamageNeighbor(t *testing.T) {
	tasks := make(map[string]pkg.Task)
	_ = createTask(tasks, pkg.Task{ID: "a", Title: "Чай", Priority: 2})
	_ = createTask(tasks, pkg.Task{ID: "b", Title: "Go", Priority: 3})
	if err := removeTask(tasks, "a"); err != nil {
		t.Fatal(err)
	}
	if _, err := getTask(tasks, "a"); !errors.Is(err, pkg.ErrNotFound) {
		t.Fatalf("ожидали удаление a: %v", err)
	}
	b, err := getTask(tasks, "b")
	if err != nil || b.Title != "Go" {
		t.Fatalf("соседняя запись испорчена: %+v, %v", b, err)
	}
}

func TestCompleteChangesOnlyDone(t *testing.T) {
	tasks := make(map[string]pkg.Task)
	before := pkg.Task{ID: "a", Title: "Go", Priority: 2, EstimateMinutes: 25}
	if err := createTask(tasks, before); err != nil {
		t.Fatal(err)
	}
	if err := completeTask(tasks, "a"); err != nil {
		t.Fatal(err)
	}
	if err := completeTask(tasks, "a"); err != nil {
		t.Fatal(err)
	}
	after, _ := getTask(tasks, "a")
	if !after.Done || after.ID != before.ID || after.Title != before.Title || after.Priority != before.Priority || after.EstimateMinutes != before.EstimateMinutes {
		t.Fatalf("после Complete изменились лишние поля: до %+v; после %+v", before, after)
	}
	if err := completeTask(tasks, "z"); !errors.Is(err, pkg.ErrNotFound) || len(tasks) != 1 {
		t.Fatalf("неизвестная задача не должна создаваться: %v, map=%v", err, tasks)
	}
}
