package application

import (
	"context"

	"github.com/alandavd/calart/calartapi/internal/domain"
	"github.com/alandavd/calart/calartapi/internal/ports"
)

type multiChannelNotifier struct {
	environment string
	notifiers   []ports.AlertNotifier
}

func NewMultiChannelNotifier(env string, notifiers []ports.AlertNotifier) ports.AlertNotifier {
	return &multiChannelNotifier{environment: env, notifiers: notifiers}
}

func (m *multiChannelNotifier) Notify(ctx context.Context, user *domain.User, report *domain.Report) error {
	var firstErr error
	for _, notifier := range m.notifiers {
		err := notifier.Notify(ctx, user, report)
		if err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

var _ ports.AlertNotifier = (*multiChannelNotifier)(nil)
