package pkg

import (
	"fmt"
	"strings"
)

type Task struct {
	ID              string
	Title           string
	Priority        int
	Done            bool
	EstimateMinutes int
}

func (t Task) Validate() error {
	if strings.TrimSpace(t.ID) == "" {
		return fmt.Errorf("%w: пустой ID", ErrInvalid)
	}
	if strings.TrimSpace(t.Title) == "" {
		return fmt.Errorf("%w: пустое название", ErrInvalid)
	}
	if t.Priority < 1 || t.Priority > 3 {
		return fmt.Errorf("%w: приоритет должен быть от 1 до 3", ErrInvalid)
	}
	if t.EstimateMinutes < 0 {
		return fmt.Errorf("%w: отрицательная длительность", ErrInvalid)
	}
	return nil
}

func New(id, title string, priority int) (Task, error) {
	task := Task{ID: id, Title: title, Priority: priority}
	if err := task.Validate(); err != nil {
		return Task{}, err
	}
	return task, nil
}

func (t *Task) Complete() {
	t.Done = true
}
