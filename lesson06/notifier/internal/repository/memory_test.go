package repository

import (
	"errors"
	"testing"

	"example.com/notifier/internal/model"
)

func TestMemorySaveByID(t *testing.T) {
	repo := NewMemory()
	if err := repo.Save(model.Notification{ID: 1, Message: "Заказ готов"}); err != nil {
		t.Fatalf("Save() err = %v, want nil", err)
	}
	n, err := repo.ByID(1)
	if err != nil {
		t.Fatalf("ByID(1) err = %v, want nil", err)
	}
	if n.Message != "Заказ готов" {
		t.Errorf("Message = %q, want Заказ готов", n.Message)
	}
}

func TestMemoryNotFound(t *testing.T) {
	repo := NewMemory()
	_, err := repo.ByID(1)
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("ByID(1) err = %v, want ErrNotFound", err)
	}
}
