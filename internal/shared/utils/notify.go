package utils

import (
	"log"
	"orrbi/internal/shared/templates"
	"strings"
)

func NotifyStatusChange(toEmail string, subject string, data templates.StatusNotificationData) {
	email := strings.TrimSpace(toEmail)
	if email == "" {
		return
	}

	renderer, err := templates.NewEmailRenderer()
	if err != nil {
		log.Printf("error inicializando renderer de correo: %v", err)
		return
	}

	htmlBody, err := renderer.RenderStatusNotification(data)
	if err != nil {
		log.Printf("error renderizando notificación para %s: %v", email, err)
		return
	}

	if err := EnqueueEmail([]string{email}, subject, htmlBody); err != nil {
		log.Printf("error encolando correo de notificación para %s: %v", email, err)
	}
}
