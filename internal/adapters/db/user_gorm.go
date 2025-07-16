package db

import (
	"context"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/alandavd/calart/calartapi/internal/domain"
	"github.com/alandavd/calart/calartapi/internal/ports"
)

type userRepository struct {
	DB *gorm.DB
}

func NewUserRepository(db *gorm.DB) (ports.UserRepository, error) {
	return &userRepository{DB: db}, nil
}

func (r *userRepository) FindNearby(ctx context.Context, lat, lon, radiusKm float64) ([]domain.User, error) {
	var users []domain.User
	radiusMeters := radiusKm * 1000
	err := r.DB.WithContext(ctx).Raw(
		`SELECT * FROM users WHERE earth_distance(ll_to_earth(?::float8, ?::float8), ll_to_earth(latitude, longitude)) <= ?`,
		lat, lon, radiusMeters,
	).Scan(&users).Error
	return users, err
}

func (r *userRepository) Save(ctx context.Context, user *domain.User) (*domain.User, error) {
	if gr := r.DB.WithContext(ctx).Model(&domain.User{}).Clauses(clause.Returning{}).Create(user); gr != nil && gr.Error != nil {
		return nil, fmt.Errorf("error creating user; %v", gr.Error)
	}
	return user, nil
}

func (r *userRepository) Find(ctx context.Context, name, email string) (*domain.User, error) {
	var user domain.User
	if err := r.DB.WithContext(ctx).First(&user, "name = ? AND email = ?", name, email).Error; err != nil {
		return nil, err
	}
	return &user, nil
}
