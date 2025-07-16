package ports

import (
	"context"

	"github.com/alandavd/calart/calartapi/internal/domain"
)

type UserRepository interface {
	FindNearby(ctx context.Context, lat, lon, radiusKm float64) ([]domain.User, error)
	Find(ctx context.Context, name, email string) (*domain.User, error)
	Save(ctx context.Context, user *domain.User) (*domain.User, error)
}
