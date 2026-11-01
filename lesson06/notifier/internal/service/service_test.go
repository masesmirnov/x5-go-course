package service

import (
	"errors"
	"testing"

	"example.com/notifier/internal/notifier"
	"example.com/notifier/internal/repository"
)

type stubNotifier struct {
	calls []string
}

func (s *stubNotifier) Send(msg string) error {
	s.calls = append(s.calls, msg)
	return nil
}

type brokenNotifier struct{}

func (brokenNotifier) Send(string) error {
	panic("драйвер канала повреждён")
}

func TestSend(t *testing.T) {
	repo := repository.NewMemory()
	stub := &stubNotifier{}
	s := New(repo, []Notifier{stub})
	n, err := s.Send("Заказ готов")
	if err != nil {
		t.Fatalf("Send() err = %v, want nil", err)
	}
	if n.ID != 1 {
		t.Errorf("ID = %d, want 1", n.ID)
	}
	if len(stub.calls) != 1 {
		t.Errorf("calls = %q, want one call", stub.calls)
	}
	saved, err := repo.ByID(1)
	if err != nil {
		t.Fatalf("ByID(1) err = %v, want nil", err)
	}
	if saved.Message != "Заказ готов" {
		t.Errorf("Message = %q, want Заказ готов", saved.Message)
	}
	n, _ = s.Send("Курьер в пути")
	if n.ID != 2 {
		t.Errorf("ID = %d, want 2", n.ID)
	}
}

func TestSendEmptyMessage(t *testing.T) {
	repo := repository.NewMemory()
	stub := &stubNotifier{}
	s := New(repo, []Notifier{stub})
	_, err := s.Send("")
	if !errors.Is(err, ErrEmptyMessage) {
		t.Errorf("err = %v, want ErrEmptyMessage", err)
	}
	if len(stub.calls) != 0 {
		t.Errorf("calls = %q, want none", stub.calls)
	}
}

func TestSendNoRecipient(t *testing.T) {
	repo := repository.NewMemory()
	s := New(repo, []Notifier{notifier.NewEmail("")})
	_, err := s.Send("Заказ готов")
	if !errors.Is(err, notifier.ErrNoRecipient) {
		t.Errorf("err = %v, want ErrNoRecipient", err)
	}
	if _, err := repo.ByID(1); !errors.Is(err, repository.ErrNotFound) {
		t.Errorf("ByID(1) err = %v, want ErrNotFound", err)
	}
}

func TestSendPanic(t *testing.T) {
	stub := &stubNotifier{}
	s := New(repository.NewMemory(), []Notifier{brokenNotifier{}, stub})
	_, err := s.Send("Заказ готов")
	if err == nil {
		t.Errorf("err = %v, want error", err)
	}
	if len(stub.calls) != 1 {
		t.Errorf("calls = %q, want one call", stub.calls)
	}
}
