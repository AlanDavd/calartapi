package db

import (
	"context"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/alandavd/calart/calartapi/internal/domain"
)

func setupUserTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open test db: %v", err)
	}
	if err := db.AutoMigrate(&domain.User{}); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}
	return db
}

func TestUserRepository_Save(t *testing.T) {
	db := setupUserTestDB(t)
	repo, err := NewUserRepository(db)
	if err != nil {
		t.Fatalf("failed to create userRepository: %v", err)
	}

	tests := []struct {
		name string
		user domain.User
	}{
		{
			name: "save user",
			user: domain.User{
				Name:      "Alice",
				Email:     "alice@example.com",
				Phone:     "+1234567890",
				Latitude:  19.4326,
				Longitude: -99.1332,
				RadiusKm:  10,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db.Exec("DELETE FROM users")
			createdUser, err := repo.Save(context.Background(), &tt.user)
			if err != nil {
				t.Fatalf("failed to save user: %v", err)
			}

			user, err := repo.Find(context.Background(), createdUser.Name, createdUser.Email)
			if err != nil {
				t.Fatalf("unexpected error on find: %v", err)
			}
			if user.Name != createdUser.Name {
				t.Errorf("expected name %q, got %q", createdUser.Name, user.Name)
			}
			if user.Email != createdUser.Email {
				t.Errorf("expected breed %q, got %q", createdUser.Email, user.Email)
			}
		})
	}
}
