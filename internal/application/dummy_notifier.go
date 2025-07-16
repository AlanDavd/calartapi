package application

import (
	"context"
	"fmt"

	"github.com/alandavd/calart/calartapi/internal/domain"
	"github.com/alandavd/calart/calartapi/internal/ports"
)

type dummyNotifier struct{}

func NewDummyNotifier() ports.AlertNotifier {
	return &dummyNotifier{}
}

func (d *dummyNotifier) Notify(ctx context.Context, user *domain.User, report *domain.Report) error {
	fmt.Printf("Alerta dummy enviada a usuario %s por reporte %s\n", user.ID, report.ID)
	return nil
}

var _ ports.AlertNotifier = (*dummyNotifier)(nil)
