package ports

import (
	"context"

	"github.com/google/uuid"

	"github.com/alandavd/calart/calartapi/internal/domain"
)

type DogRepository interface {
	Save(ctx context.Context, dog *domain.Dog) (*domain.Dog, error)
	FindByID(ctx context.Context, id uuid.UUID) (*domain.Dog, error)
}
