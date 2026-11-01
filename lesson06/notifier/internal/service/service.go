package service

import (
	"errors"
	"fmt"

	"example.com/notifier/internal/model"
)

var ErrEmptyMessage = errors.New("empty message")

type Notifier interface {
	Send(msg string) error
}

type Repository interface {
	Save(n model.Notification) error
}

type Service struct {
	repo      Repository
	notifiers []Notifier
	nextID    int
}

func New(repo Repository, notifiers []Notifier) *Service {
	return &Service{repo: repo, notifiers: notifiers, nextID: 1}
}

func (s *Service) Send(msg string) (model.Notification, error) {
	if msg == "" {
		return model.Notification{}, ErrEmptyMessage
	}
	if err := s.dispatch(msg); err != nil {
		return model.Notification{}, fmt.Errorf("dispatch: %w", err)
	}
	n := model.Notification{ID: s.nextID, Message: msg}
	if err := s.repo.Save(n); err != nil {
		return model.Notification{}, err
	}
	s.nextID++
	return n, nil
}

func (s *Service) dispatch(msg string) error {
	var errs []error
	for _, n := range s.notifiers {
		if err := safeSend(n, msg); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func safeSend(n Notifier, msg string) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("notifier panic: %v", r)
		}
	}()
	return n.Send(msg)
}
