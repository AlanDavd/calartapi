package application

import (
	"context"
	"fmt"

	"github.com/alandavd/calart/calartapi/internal/domain"
	"github.com/alandavd/calart/calartapi/internal/ports"
)

type EmailSender interface {
	SendEmail(ctx context.Context, to, subject, body string) error
}

type emailNotifier struct {
	sender EmailSender
}

func NewEmailNotifier(emailSender EmailSender) ports.AlertNotifier {
	return &emailNotifier{sender: emailSender}
}

func (e *emailNotifier) Notify(ctx context.Context, user *domain.User, report *domain.Report) error {
	subject := fmt.Sprintf("Alerta: Perro %s", report.Type)
	body := fmt.Sprintf("Hola %s,\n\nSe reportó un perro %s cerca de tu zona: %s\nDetalles: %s", user.Name, report.Type, report.Location, report.Details)
	return e.sender.SendEmail(ctx, user.Email, subject, body)
}

var _ ports.AlertNotifier = (*emailNotifier)(nil)
