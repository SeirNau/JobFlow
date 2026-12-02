package pkg

import "errors"

var (
	ErrInvalid  = errors.New("некорректная задача")
	ErrNotFound = errors.New("задача не найдена")
	ErrConflict = errors.New("ID уже занят")
)
