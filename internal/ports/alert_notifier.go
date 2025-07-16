package ports

import (
	"context"

	"github.com/alandavd/calart/calartapi/internal/domain"
)

type AlertNotifier interface {
	Notify(ctx context.Context, user *domain.User, report *domain.Report) error
}
