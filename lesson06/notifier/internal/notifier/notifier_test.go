package notifier

import (
	"errors"
	"testing"
)

func TestSendNoRecipient(t *testing.T) {
	err := NewEmail("").Send("Заказ готов")
	if !errors.Is(err, ErrNoRecipient) {
		t.Errorf("email err = %v, want ErrNoRecipient", err)
	}
	if !errors.Is(err, &SendError{channel: "email"}) {
		t.Errorf("email err = %v, want email SendError", err)
	}
	err = NewPush("").Send("Заказ готов")
	if !errors.Is(err, &SendError{channel: "push"}) {
		t.Errorf("push err = %v, want push SendError", err)
	}
}

func TestSendOK(t *testing.T) {
	if err := NewEmail("student@example.com").Send("Заказ готов"); err != nil {
		t.Errorf("email err = %v, want nil", err)
	}
	if err := NewPush("device-42").Send("Заказ готов"); err != nil {
		t.Errorf("push err = %v, want nil", err)
	}
}
