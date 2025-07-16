package db

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/alandavd/calart/calartapi/internal/domain"
)

func setupReportTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open test db: %v", err)
	}
	if err := db.AutoMigrate(&domain.Report{}); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}
	return db
}

func TestReportRepository_SaveAndFindByID(t *testing.T) {
	db := setupReportTestDB(t)
	repo, err := NewReportRepository(db)
	if err != nil {
		t.Fatalf("failed to create reportRepository: %v", err)
	}

	tests := []struct {
		name      string
		report    domain.Report
		wantError bool
	}{
		{
			name: "save and find success",
			report: domain.Report{
				ID:       uuid.New(),
				DogID:    uuid.New(),
				Type:     "lost",
				Location: "19.4326,-99.1332",
				Date:     time.Now().UTC(),
				Details:  "Se perdió cerca del parque",
				Status:   "active",
			},
			wantError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db.Exec("DELETE FROM reports")
			report, err := repo.Save(context.Background(), &tt.report)
			if tt.wantError {
				if err == nil {
					t.Errorf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error on save: %v", err)
			}

			got, err := repo.FindByID(context.Background(), tt.report.ID)
			if err != nil {
				t.Fatalf("unexpected error on find: %v", err)
			}
			if got == nil {
				t.Fatalf("expected report, got nil")
			}
			if got.Type != report.Type {
				t.Errorf("expected type %q, got %q", report.Type, got.Type)
			}
			if got.Location != report.Location {
				t.Errorf("expected location %q, got %q", report.Location, got.Location)
			}
		})
	}
}

func TestReportRepository_FindByID_NotFound(t *testing.T) {
	db := setupReportTestDB(t)
	repo, err := NewReportRepository(db)
	if err != nil {
		t.Fatalf("failed to create reportRepository: %v", err)
	}

	_, err = repo.FindByID(context.Background(), uuid.New())
	if err == nil {
		t.Errorf("expected error for not found, got nil")
	} else if got, want := err.Error(), "record not found"; !contains(got, want) {
		t.Errorf("expected error to contain %q, got %q", want, got)
	}
}
