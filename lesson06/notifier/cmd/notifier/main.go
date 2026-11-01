package main

import (
	"fmt"

	"example.com/notifier/internal/config"
	"example.com/notifier/internal/handler"
	"example.com/notifier/internal/notifier"
	"example.com/notifier/internal/repository"
	"example.com/notifier/internal/service"
)

func main() {
	repo := repository.NewMemory()
	notifications := service.New(repo, []service.Notifier{
		notifier.NewEmail(config.EmailAddress()),
		notifier.NewPush(config.DeviceID()),
	})
	h := handler.New(notifications)

	n, err := h.Send(handler.SendRequest{Message: "Заказ готов"})
	if err != nil {
		fmt.Println("ошибка:", err)
		return
	}
	fmt.Printf("отправлено уведомление: %+v\n", n)
}
