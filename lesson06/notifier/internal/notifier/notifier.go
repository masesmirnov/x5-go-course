package notifier

import (
	"errors"
	"fmt"
)

var ErrNoRecipient = errors.New("no recipient")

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

func NewEmail(address string) EmailNotifier {
	return EmailNotifier{BaseNotifier: BaseNotifier{Channel: "email"}, Address: address}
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

func NewPush(deviceID string) PushNotifier {
	return PushNotifier{BaseNotifier: BaseNotifier{Channel: "push"}, DeviceID: deviceID}
}

func (n PushNotifier) Send(msg string) error {
	if n.DeviceID == "" {
		return &SendError{channel: n.Channel, err: ErrNoRecipient}
	}
	n.Log("to " + n.DeviceID + ": " + msg)
	return nil
}
