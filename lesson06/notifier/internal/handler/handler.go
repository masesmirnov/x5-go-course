package handler

import "example.com/notifier/internal/model"

type NotificationService interface {
	Send(msg string) (model.Notification, error)
}

type Handler struct {
	notifications NotificationService
}

type SendRequest struct {
	Message string
}

func New(notifications NotificationService) *Handler {
	return &Handler{notifications: notifications}
}

func (h *Handler) Send(request SendRequest) (model.Notification, error) {
	return h.notifications.Send(request.Message)
}
