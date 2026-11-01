package repository

import (
	"errors"

	"example.com/notifier/internal/model"
)

var ErrNotFound = errors.New("notification not found")

type Memory struct {
	notifications map[int]model.Notification
}

func NewMemory() *Memory {
	return &Memory{notifications: make(map[int]model.Notification)}
}

func (m *Memory) Save(n model.Notification) error {
	m.notifications[n.ID] = n
	return nil
}

func (m *Memory) ByID(id int) (model.Notification, error) {
	n, ok := m.notifications[id]
	if !ok {
		return model.Notification{}, ErrNotFound
	}
	return n, nil
}
