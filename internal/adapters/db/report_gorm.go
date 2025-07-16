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

type reportRepository struct {
	DB *gorm.DB
}

func NewReportRepository(db *gorm.DB) (ports.ReportRepository, error) {
	return &reportRepository{DB: db}, nil
}

func (r *reportRepository) Save(ctx context.Context, report *domain.Report) (*domain.Report, error) {
	if gr := r.DB.WithContext(ctx).Model(&domain.Report{}).Clauses(clause.Returning{}).Create(report); gr != nil && gr.Error != nil {
		return nil, fmt.Errorf("error creating report; %v", gr.Error)
	}
	return report, nil
}

func (r *reportRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Report, error) {
	var report domain.Report
	if err := r.DB.WithContext(ctx).First(&report, "id = ?", id.String()).Error; err != nil {
		return nil, err
	}
	return &report, nil
}

// Nota: FindNearby es un stub, la lógica geoespacial se puede mejorar
func (r *reportRepository) FindNearby(ctx context.Context, location string, radiusKm float64) ([]domain.Report, error) {
	var reports []domain.Report
	if err := r.DB.WithContext(ctx).Find(&reports).Error; err != nil {
		return nil, err
	}
	return reports, nil
}
