package ports

import (
	"context"

	"github.com/google/uuid"

	"github.com/alandavd/calart/calartapi/internal/domain"
)

type ReportRepository interface {
	Save(ctx context.Context, report *domain.Report) (*domain.Report, error)
	FindByID(ctx context.Context, id uuid.UUID) (*domain.Report, error)
	FindNearby(ctx context.Context, location string, radiusKm float64) ([]domain.Report, error)
}
