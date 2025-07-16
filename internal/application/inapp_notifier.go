package application

import (
	"context"
	"fmt"

	"github.com/alandavd/calart/calartapi/internal/domain"
	"github.com/alandavd/calart/calartapi/internal/ports"
)

type InAppNotifier struct {
	reportRepo ports.ReportRepository
	publisher  ports.AlertPublisher
}

func NewInAppNotifier(reportRepo ports.ReportRepository, publisher ports.AlertPublisher) ports.AlertNotifier {
	return &InAppNotifier{
		reportRepo: reportRepo,
		publisher:  publisher,
	}
}

func (n *InAppNotifier) Notify(ctx context.Context, user *domain.User, report *domain.Report) error {
	if n.publisher == nil {
		return fmt.Errorf("InApp publisher invalid")
	}
	alert := domain.Alert{
		UserID:   user.ID,
		ReportID: report.ID,
		SentAt:   report.Date,
	}
	n.publisher.Publish(alert)
	return nil
}

var _ ports.AlertNotifier = (*InAppNotifier)(nil)
