package db

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/alandavd/calart/calartapi/internal/domain"
)

func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open test db: %v", err)
	}
	if err := db.AutoMigrate(&domain.Dog{}); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}
	return db
}

func TestDogRepository_SaveAndFindByID(t *testing.T) {
	db := setupTestDB(t)
	repo, err := NewDogRepository(db)
	if err != nil {
		t.Errorf("NewDogRepository failed initialization; %v", err)
	}

	tests := []struct {
		name      string
		dog       domain.Dog
		wantError bool
	}{
		{
			name: "save and find success",
			dog: domain.Dog{
				ID:          uuid.New(),
				Name:        "Firulais",
				Breed:       "Labrador",
				Description: "Bonito",
				PhotoURL:    "http://example.com/photo.jpg",
			},
			wantError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Save
			dog, err := repo.Save(context.Background(), &tt.dog)
			if tt.wantError {
				if err == nil {
					t.Errorf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error on save: %v", err)
			}

			// FindByID
			got, err := repo.FindByID(context.Background(), tt.dog.ID)
			if err != nil {
				t.Fatalf("unexpected error on find: %v", err)
			}
			if got == nil {
				t.Fatalf("expected dog, got nil")
			}
			if got.Name != dog.Name {
				t.Errorf("expected name %q, got %q", dog.Name, got.Name)
			}
			if got.Breed != dog.Breed {
				t.Errorf("expected breed %q, got %q", dog.Breed, got.Breed)
			}
		})
	}
}

func TestDogRepository_FindByID_NotFound(t *testing.T) {
	db := setupTestDB(t)
	repo, err := NewDogRepository(db)
	if err != nil {
		t.Errorf("NewDogRepository failed initialization; %v", err)
	}

	_, err = repo.FindByID(context.Background(), uuid.New())
	if err == nil {
		t.Errorf("expected error for not found, got nil")
	} else if got, want := err.Error(), "record not found"; !contains(got, want) {
		t.Errorf("expected error to contain %q, got %q", want, got)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || (len(s) > len(substr) && (contains(s[1:], substr) || contains(s[:len(s)-1], substr)))) || (len(substr) == 0)
}
