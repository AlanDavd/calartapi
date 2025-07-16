package db

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/alandavd/calart/calartapi/internal/domain"
	"github.com/alandavd/calart/calartapi/internal/ports"
)

type dogRepository struct {
	DB *gorm.DB
}

func NewDogRepository(db *gorm.DB) (ports.DogRepository, error) {
	return &dogRepository{DB: db}, nil
}

func (r *dogRepository) Save(ctx context.Context, dog *domain.Dog) (*domain.Dog, error) {
	if gr := r.DB.WithContext(ctx).Model(&domain.Dog{}).Clauses(clause.Returning{}).Create(dog); gr != nil && gr.Error != nil {
		return nil, fmt.Errorf("error creating dog; %v", gr.Error)
	}
	return dog, nil
}

func (r *dogRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Dog, error) {
	var dog domain.Dog
	if err := r.DB.WithContext(ctx).First(&dog, "id = ?", id.String()).Error; err != nil {
		return nil, err
	}
	return &dog, nil
}
