package utils

import (
	"context"
	"fmt"
	"log"
	"mime"
	"net/mail"
	"net/smtp"
	"orrbi/config"
	"strings"

	"github.com/resend/resend-go/v3"
)

func SanitizeEmailHeader(value string) string {
	cleaned := strings.ReplaceAll(value, "\r", " ")
	cleaned = strings.ReplaceAll(cleaned, "\n", " ")
	cleaned = strings.ReplaceAll(cleaned, "\x00", "")
	return strings.TrimSpace(cleaned)
}

func validateEmailAddress(raw string) (string, error) {
	cleaned := SanitizeEmailHeader(raw)
	if cleaned == "" {
		return "", fmt.Errorf("dirección de correo vacía")
	}
	addr, err := mail.ParseAddress(cleaned)
	if err != nil {
		return "", fmt.Errorf("dirección de correo inválida: %w", err)
	}
	return addr.Address, nil
}

func SendEmailSync(ctx context.Context, to []string, subject string, htmlBody string) error {
	return SendEmailSyncWithReplyTo(ctx, to, subject, htmlBody, "")
}

func SendEmailSyncWithReplyTo(ctx context.Context, to []string, subject string, htmlBody string, replyTo string) error {
	cleanSubject := SanitizeEmailHeader(subject)

	cleanReplyTo := ""
	if strings.TrimSpace(replyTo) != "" {
		parsedReplyTo, err := validateEmailAddress(replyTo)
		if err != nil {
			return fmt.Errorf("reply-to inválido: %w", err)
		}
		cleanReplyTo = parsedReplyTo
	}

	filtered := make([]string, 0, len(to))
	for _, recipient := range to {
		parsedTo, err := validateEmailAddress(recipient)
		if err != nil {
			return fmt.Errorf("destinatario inválido: %w", err)
		}
		if IsDemoEmail(parsedTo) {
			log.Printf("[DEMO] envío de correo omitido para %s (%s)", parsedTo, cleanSubject)
			continue
		}
		filtered = append(filtered, parsedTo)
	}
	if len(filtered) == 0 {
		return nil
	}
	to = filtered

	log.Println("Intentando enviar correo vía Google SMTP...")
	err := sendWithGoogle(to, cleanSubject, htmlBody, cleanReplyTo)
	if err == nil {
		return nil
	}

	log.Printf("Google SMTP falló: %v. Reintentando con Resend...", err)

	err = sendWithResend(ctx, to, cleanSubject, htmlBody, cleanReplyTo)
	if err != nil {
		log.Printf("Resend también falló: %v", err)
		return fmt.Errorf("todos los servicios de email fallaron: %w", err)
	}

	log.Println("Correo enviado exitosamente vía Resend")
	return nil
}

func sendWithGoogle(to []string, subject string, htmlBody string, replyTo string) error {
	emailConfig := config.GetEmailConfig()

	cleanFrom, err := validateEmailAddress(emailConfig.From)
	if err != nil {
		return fmt.Errorf("remitente inválido: %w", err)
	}

	from := fmt.Sprintf("Formulario de Contacto <%s>", cleanFrom)
	encodedSubject := mime.QEncoding.Encode("utf-8", SanitizeEmailHeader(subject))

	msg := fmt.Appendf(nil, "To: %s\r\n"+
		"From: %s\r\n"+
		"Subject: %s\r\n"+
		"MIME-Version: 1.0\r\n"+
		"Content-Type: text/html; charset=\"UTF-8\"\r\n",
		to[0], from, encodedSubject)

	if replyTo != "" {
		msg = fmt.Appendf(msg, "Reply-To: %s\r\n", replyTo)
	}

	msg = fmt.Appendf(msg, "\r\n%s", htmlBody)

	auth := smtp.PlainAuth("", emailConfig.SMTPUser, emailConfig.SMTPPass, emailConfig.SMTPHost)
	addr := fmt.Sprintf("%s:%s", emailConfig.SMTPHost, emailConfig.SMTPPort)

	return smtp.SendMail(addr, auth, cleanFrom, to, msg)
}

func sendWithResend(ctx context.Context, to []string, subject string, htmlBody string, replyTo string) error {
	emailConfig := config.GetEmailConfig()
	client := resend.NewClient(emailConfig.SMTPPassKey)

	from := "Formulario de Contacto <support@mmabitec.me>"

	params := &resend.SendEmailRequest{
		From:    from,
		To:      to,
		Html:    htmlBody,
		Subject: subject,
	}

	if replyTo != "" {
		params.ReplyTo = replyTo
	}

	_, err := client.Emails.Send(params)
	if err != nil {
		fmt.Println(err.Error())
		return err
	}

	return nil
}
