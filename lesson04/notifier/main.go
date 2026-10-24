package main

import (
	"errors"
	"fmt"
)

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
	if msg == "" {
		return errors.New("empty message")
	}
	n.Log("to " + n.Address + ": " + msg)
	return nil
}

type PushNotifier struct {
	BaseNotifier
	DeviceID string
}

func (n PushNotifier) Send(msg string) error {
	if msg == "" {
		return errors.New("empty message")
	}
	n.Log("to " + n.DeviceID + ": " + msg)
	return nil
}

var (
	_ Notifier = EmailNotifier{}
	_ Notifier = PushNotifier{}
)

func Dispatch(all []Notifier, msg string) error {
	for _, n := range all {
		if err := n.Send(msg); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	all := []Notifier{
		EmailNotifier{BaseNotifier: BaseNotifier{Channel: "email"}, Address: "student@example.com"},
		PushNotifier{BaseNotifier: BaseNotifier{Channel: "push"}, DeviceID: "device-42"},
	}
	if err := Dispatch(all, "Заказ готов"); err != nil {
		fmt.Println("не удалось отправить:", err)
	}
	if err := Dispatch(all, ""); err != nil {
		fmt.Println("не удалось отправить:", err)
	}
}
