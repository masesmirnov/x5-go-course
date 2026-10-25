package main

import (
	"errors"
	"fmt"
	"os"
)

var (
	ErrEmptyMessage = errors.New("empty message")
	ErrNoRecipient  = errors.New("no recipient")
)

type SendError struct {
	channel string
	err     error
}

func (e *SendError) Error() string {
	return fmt.Sprintf("channel %s: %v", e.channel, e.err)
}

func (e *SendError) Unwrap() error {
	return e.err
}

func (e *SendError) Is(target error) bool {
	t, ok := target.(*SendError)
	if !ok {
		return false
	}
	return e.channel == t.channel
}

type Notifier interface {
	Send(msg string) error
}

type BaseNotifier struct {
	Channel string
}

func (b BaseNotifier) Log(msg string) {
	fmt.Println(b.Channel, msg)
}

type EmailNotifier struct {
	BaseNotifier
	Address string
}

func (n EmailNotifier) Send(msg string) error {
	if n.Address == "" {
		return &SendError{channel: n.Channel, err: ErrNoRecipient}
	}
	n.Log("to " + n.Address + ": " + msg)
	return nil
}

type PushNotifier struct {
	BaseNotifier
	DeviceID string
}

func (n PushNotifier) Send(msg string) error {
	if n.DeviceID == "" {
		return &SendError{channel: n.Channel, err: ErrNoRecipient}
	}
	n.Log("to " + n.DeviceID + ": " + msg)
	return nil
}

type BrokenNotifier struct{}

func (BrokenNotifier) Send(string) error {
	panic("драйвер канала повреждён")
}

var (
	_ Notifier = EmailNotifier{}
	_ Notifier = PushNotifier{}
	_ Notifier = BrokenNotifier{}
)

func safeSend(n Notifier, msg string) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("notifier panic: %v", r)
		}
	}()
	return n.Send(msg)
}

func Dispatch(all []Notifier, msg string) error {
	if msg == "" {
		return fmt.Errorf("dispatch: %w", ErrEmptyMessage)
	}
	var errs []error
	for _, n := range all {
		if err := safeSend(n, msg); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func main() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("паника:", r)
			os.Exit(2)
		}
	}()

	all := []Notifier{
		EmailNotifier{BaseNotifier: BaseNotifier{Channel: "email"}, Address: "student@example.com"},
		PushNotifier{BaseNotifier: BaseNotifier{Channel: "push"}},
		BrokenNotifier{},
	}

	err := Dispatch(all, "Заказ готов")
	fmt.Println(err)
	fmt.Println("нет получателя:", errors.Is(err, ErrNoRecipient))
	fmt.Println("упал push:", errors.Is(err, &SendError{channel: "push"}))
	var sendErr *SendError
	if errors.As(err, &sendErr) {
		fmt.Println("канал:", sendErr.channel)
	}

	err = Dispatch(all, "")
	fmt.Println(err)
	fmt.Println("пустое сообщение:", errors.Is(err, ErrEmptyMessage))
}
