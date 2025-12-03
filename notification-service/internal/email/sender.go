// Package email provides functionality for sending emails.
package email

import (
	"bytes"
	"crypto/tls"
	"fmt"
	"html/template"
	"log/slog"
	"net/smtp"
	"path/filepath"

	"notification-service/internal/config"
)

const (
	mimeVersionHeader = "MIME-version: 1.0;\n"
	contentTypeHeader = "Content-Type: text/html; charset=\"UTF-8\";\n"
)

// Sender определяет интерфейс для отправки электронных писем.
type Sender interface {
	SendConfirmationEmail(toEmail, token string) error
	SendPasswordChangedEmail(toEmail string) error
	SendEmailUpdateConfirmationEmail(toEmail, token string) error
	SendPasswordResetEmail(toEmail, token string) error
}

type emailSender struct {
	cfg      *config.Config // Используем общую конфигурацию
	log      *slog.Logger
	template *template.Template
}

// NewEmailSender создает новый экземпляр EmailSender.
func NewEmailSender(cfg *config.Config, log *slog.Logger) Sender {
	// Загружаем и парсим все HTML-шаблоны из директории
	tmpl, err := template.ParseGlob(filepath.Join("internal", "email", "templates", "*.html"))
	if err != nil {
		log.Error("failed to parse email templates", slog.String("error", err.Error()))
		panic("failed to parse email templates")
	}

	return &emailSender{
		cfg:      cfg,
		log:      log,
		template: tmpl,
	}
}

// sendEmail is a helper function to send an email.
func (s *emailSender) sendEmail(toEmail, subject, templateName string, data interface{}, op string) error {
	log := s.log.With(slog.String("op", op), slog.String("to_email", toEmail))

	var body bytes.Buffer
	if err := s.template.ExecuteTemplate(&body, templateName, data); err != nil {
		log.Error("failed to execute email template", slog.String("template", templateName), slog.String("error", err.Error()))
		return fmt.Errorf("%s: failed to execute template %s: %w", op, templateName, err)
	}

	headers := mimeVersionHeader
	headers += fmt.Sprintf("From: %s\n", s.cfg.SMTP.From)
	headers += fmt.Sprintf("To: %s\n", toEmail)
	headers += fmt.Sprintf("Subject: %s\n", subject)
	headers += contentTypeHeader

	msg := headers + "\r\n" + body.String()

	// smtp.SendMail does not support SMTPS on port 465.
	// We need to use a custom implementation with TLS.
	addr := fmt.Sprintf("%s:%d", s.cfg.SMTP.Host, s.cfg.SMTP.Port)
	auth := smtp.PlainAuth("", s.cfg.SMTP.Username, s.cfg.SMTP.Password, s.cfg.SMTP.Host)

	// TLS config
	tlsconfig := &tls.Config{
		InsecureSkipVerify: false, // Should be false in production
		ServerName:         s.cfg.SMTP.Host,
	}

	log.Debug("dialing TLS connection")
	conn, err := tls.Dial("tcp", addr, tlsconfig)
	if err != nil {
		log.Error("failed to dial TLS", slog.String("addr", addr), slog.String("error", err.Error()))
		return fmt.Errorf("%s: failed to dial TLS: %w", op, err)
	}
	defer conn.Close()
	log.Debug("TLS connection established")

	// Create a new SMTP client
	client, err := smtp.NewClient(conn, s.cfg.SMTP.Host)
	if err != nil {
		log.Error("failed to create smtp client", slog.String("error", err.Error()))
		return fmt.Errorf("%s: failed to create smtp client: %w", op, err)
	}
	defer client.Close()

	log.Debug("authenticating with SMTP server")
	// Authenticate
	if err = client.Auth(auth); err != nil {
		log.Error("failed to authenticate", slog.String("error", err.Error()))
		return fmt.Errorf("%s: failed to authenticate: %w", op, err)
	}
	log.Debug("authentication successful")

	log.Debug("setting sender and recipient")
	// Set the sender and recipient
	if err = client.Mail(s.cfg.SMTP.From); err != nil {
		log.Error("failed to set sender", slog.String("from", s.cfg.SMTP.From), slog.String("error", err.Error()))
		return fmt.Errorf("%s: failed to set sender: %w", op, err)
	}
	if err = client.Rcpt(toEmail); err != nil {
		log.Error("failed to set recipient", slog.String("to", toEmail), slog.String("error", err.Error()))
		return fmt.Errorf("%s: failed to set recipient: %w", op, err)
	}
	log.Debug("sender and recipient set")

	// Send the email body.
	log.Debug("sending email body")
	wc, err := client.Data()
	if err != nil {
		log.Error("failed to get data writer", slog.String("error", err.Error()))
		return fmt.Errorf("%s: failed to get data writer: %w", op, err)
	}
	if _, err = wc.Write([]byte(msg)); err != nil {
		log.Error("failed to write message body", slog.String("error", err.Error()))
		return fmt.Errorf("%s: failed to write message body: %w", op, err)
	}
	if err = wc.Close(); err != nil {
		log.Error("failed to close data writer", slog.String("error", err.Error()))
		return fmt.Errorf("%s: failed to close data writer: %w", op, err)
	}
	log.Debug("email body sent")

	// Quit the client
	err = client.Quit()
	if err != nil {
		log.Warn("failed to quit smtp client gracefully", slog.String("error", err.Error()))
	}

	log.Info("email sent successfully", slog.String("subject", subject))
	return nil
}

// SendConfirmationEmail отправляет письмо с подтверждением регистрации.
func (s *emailSender) SendConfirmationEmail(toEmail, token string) error {
	const op = "email.SendConfirmationEmail"
	confirmationLink := fmt.Sprintf("%s/confirm-registration?token=%s", s.cfg.FrontendURL, token)
	data := struct{ ConfirmationLink string }{ConfirmationLink: confirmationLink}
	return s.sendEmail(toEmail, "Confirm Your Registration", "confirmation.html", data, op)
}

// SendPasswordChangedEmail отправляет письмо с уведомлением о смене пароля.
func (s *emailSender) SendPasswordChangedEmail(toEmail string) error {
	const op = "email.SendPasswordChangedEmail"
	return s.sendEmail(toEmail, "Your Password Has Been Changed", "password_changed.html", nil, op)
}

// SendEmailUpdateConfirmationEmail отправляет письмо для подтверждения смены email.
func (s *emailSender) SendEmailUpdateConfirmationEmail(toEmail, token string) error {
	const op = "email.SendEmailUpdateConfirmationEmail"
	confirmationLink := fmt.Sprintf("%s/confirm-email-update?token=%s", s.cfg.FrontendURL, token)
	data := struct{ ConfirmationLink string }{ConfirmationLink: confirmationLink}
	return s.sendEmail(toEmail, "Confirm Your New Email Address", "email_update_confirmation.html", data, op)
}

// SendPasswordResetEmail отправляет письмо для сброса пароля.
func (s *emailSender) SendPasswordResetEmail(toEmail, token string) error {
	const op = "email.SendPasswordResetEmail"
	resetLink := fmt.Sprintf("%s/reset-password?token=%s", s.cfg.FrontendURL, token)
	data := struct{ ResetLink string }{ResetLink: resetLink}
	return s.sendEmail(toEmail, "Password Reset Request", "password_reset.html", data, op)
}
