package main

import (
	"errors"
	"testing"
)

type stubNotifier struct {
	calls []string
	err   error
}

func (s *stubNotifier) Send(msg string) error {
	s.calls = append(s.calls, msg)
	return s.err
}

func TestDispatchCallsAll(t *testing.T) {
	first := &stubNotifier{}
	second := &stubNotifier{}
	err := Dispatch([]Notifier{first, second}, "Заказ готов")
	if err != nil {
		t.Errorf("err = %v, want nil", err)
	}
	if len(first.calls) != 1 || first.calls[0] != "Заказ готов" {
		t.Errorf("first calls = %q, want [Заказ готов]", first.calls)
	}
	if len(second.calls) != 1 || second.calls[0] != "Заказ готов" {
		t.Errorf("second calls = %q, want [Заказ готов]", second.calls)
	}
}

func TestDispatchStopsOnError(t *testing.T) {
	failed := &stubNotifier{err: errors.New("channel is down")}
	next := &stubNotifier{}
	err := Dispatch([]Notifier{failed, next}, "Заказ готов")
	if err != failed.err {
		t.Errorf("err = %v, want %v", err, failed.err)
	}
	if len(next.calls) != 0 {
		t.Errorf("next calls = %q, want none", next.calls)
	}
}

func TestDispatchNoNotifiers(t *testing.T) {
	err := Dispatch(nil, "Заказ готов")
	if err != nil {
		t.Errorf("err = %v, want nil", err)
	}
}

func TestSendEmptyMessage(t *testing.T) {
	email := EmailNotifier{BaseNotifier: BaseNotifier{Channel: "email"}, Address: "student@example.com"}
	if err := email.Send(""); err == nil {
		t.Errorf("email err = %v, want error", err)
	}
	push := PushNotifier{BaseNotifier: BaseNotifier{Channel: "push"}, DeviceID: "device-42"}
	if err := push.Send(""); err == nil {
		t.Errorf("push err = %v, want error", err)
	}
}

func TestBaseNotifierEmbedded(t *testing.T) {
	email := EmailNotifier{BaseNotifier: BaseNotifier{Channel: "email"}, Address: "student@example.com"}
	if email.Channel != "email" {
		t.Errorf("Channel = %q, want email", email.Channel)
	}
	push := PushNotifier{BaseNotifier: BaseNotifier{Channel: "push"}, DeviceID: "device-42"}
	if push.Channel != "push" {
		t.Errorf("Channel = %q, want push", push.Channel)
	}
}
