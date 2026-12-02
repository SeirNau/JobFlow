package pkg

import (
	"errors"
	"testing"
)

func TestNewValidationTable(t *testing.T) {
	cases := []struct {
		name     string
		id       string
		title    string
		priority int
		wantErr  bool
	}{
		{"успех_приоритет_1", "a", "Чай", 1, false},
		{"успех_приоритет_3", "b", "Go", 3, false},
		{"пустой_ID", "", "Чай", 2, true},
		{"пробельный_ID", "   ", "Чай", 2, true},
		{"пробельное_название", "a", "  ", 2, true},
		{"приоритет_0", "a", "Чай", 0, true},
		{"приоритет_4", "a", "Чай", 4, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := New(tc.id, tc.title, tc.priority)
			if tc.wantErr {
				if !errors.Is(err, ErrInvalid) {
					t.Fatalf("вход: id=%q title=%q priority=%d; ждали ErrInvalid; получили %v", tc.id, tc.title, tc.priority, err)
				}
				if got != (Task{}) {
					t.Fatalf("при отказе ждали нулевую Task, получили %+v", got)
				}
			} else {
				if err != nil {
					t.Fatalf("ожидали успех, получили ошибку %v", err)
				}
				if got.ID != tc.id || got.Title != tc.title || got.Priority != tc.priority || got.Done {
					t.Fatalf("вход %q/%q/%d; результат %+v", tc.id, tc.title, tc.priority, got)
				}
			}
		})
	}
}

func TestCopyAndComplete(t *testing.T) {
	original, err := New("a", "Чай", 1)
	if err != nil {
		t.Fatal(err)
	}
	copy := original
	copy.Complete()
	copy.Complete()
	if original.Done || !copy.Done || original.ID != copy.ID || original.Priority != copy.Priority {
		t.Fatalf("ожидали оригинал false, копию true; получили %v/%v", original.Done, copy.Done)
	}
}
