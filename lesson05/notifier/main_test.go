package main

import (
	"errors"
	"testing"
)

type stubNotifier struct {
	calls []string
}

func (s *stubNotifier) Send(msg string) error {
	s.calls = append(s.calls, msg)
	return nil
}

func TestDispatchEmptyMessage(t *testing.T) {
	stub := &stubNotifier{}
	err := Dispatch([]Notifier{stub}, "")
	if !errors.Is(err, ErrEmptyMessage) {
		t.Errorf("err = %v, want ErrEmptyMessage", err)
	}
	if len(stub.calls) != 0 {
		t.Errorf("calls = %q, want none", stub.calls)
	}
}

func TestDispatchOK(t *testing.T) {
	stub := &stubNotifier{}
	email := EmailNotifier{BaseNotifier: BaseNotifier{Channel: "email"}, Address: "student@example.com"}
	err := Dispatch([]Notifier{email, stub}, "Заказ готов")
	if err != nil {
		t.Errorf("err = %v, want nil", err)
	}
	if len(stub.calls) != 1 {
		t.Errorf("calls = %q, want one call", stub.calls)
	}
}

func TestDispatchSendError(t *testing.T) {
	email := EmailNotifier{BaseNotifier: BaseNotifier{Channel: "email"}}
	push := PushNotifier{BaseNotifier: BaseNotifier{Channel: "push"}, DeviceID: "device-42"}
	err := Dispatch([]Notifier{email, push}, "Заказ готов")
	if !errors.Is(err, ErrNoRecipient) {
		t.Errorf("err = %v, want ErrNoRecipient", err)
	}
	if !errors.Is(err, &SendError{channel: "email"}) {
		t.Errorf("err = %v, want email SendError", err)
	}
	if errors.Is(err, &SendError{channel: "push"}) {
		t.Errorf("err = %v, want no push SendError", err)
	}
	var sendErr *SendError
	if !errors.As(err, &sendErr) {
		t.Fatalf("err = %v, want SendError", err)
	}
	if sendErr.channel != "email" {
		t.Errorf("channel = %q, want email", sendErr.channel)
	}
}

func TestSafeSendPanic(t *testing.T) {
	err := safeSend(BrokenNotifier{}, "Заказ готов")
	if err == nil {
		t.Errorf("err = %v, want error", err)
	}
}

func TestDispatchAfterPanic(t *testing.T) {
	stub := &stubNotifier{}
	err := Dispatch([]Notifier{BrokenNotifier{}, stub}, "Заказ готов")
	if err == nil {
		t.Errorf("err = %v, want error", err)
	}
	if len(stub.calls) != 1 {
		t.Errorf("calls = %q, want one call", stub.calls)
	}
}

func TestSendErrorUnwrap(t *testing.T) {
	err := &SendError{channel: "push", err: ErrNoRecipient}
	if errors.Unwrap(err) != ErrNoRecipient {
		t.Errorf("Unwrap = %v, want ErrNoRecipient", errors.Unwrap(err))
	}
}
