package application

import (
	"context"

	"github.com/alandavd/calart/calartapi/internal/domain"
	"github.com/alandavd/calart/calartapi/internal/ports"
)

type ReportService interface {
	RegisterReport(ctx context.Context, report *domain.Report) error
	GetNearbyReports(ctx context.Context, location string, radiusKm float64) ([]domain.Report, error)
}

type reportService struct {
	reportRepo ports.ReportRepository
	dogRepo    ports.DogRepository
	userRepo   ports.UserRepository
	notifier   NotifierManager
}

func NewReportService(reportRepo ports.ReportRepository, dogRepo ports.DogRepository, userRepo ports.UserRepository, notifier NotifierManager) *reportService {
	return &reportService{
		reportRepo: reportRepo,
		dogRepo:    dogRepo,
		userRepo:   userRepo,
		notifier:   notifier,
	}
}

func (s *reportService) RegisterReport(ctx context.Context, report *domain.Report) error {
	createdReport, err := s.reportRepo.Save(ctx, report)
	if err != nil {
		return err
	}
	loc, err := domain.ParseLocation(createdReport.Location)
	if err != nil {
		return err
	}
	users, err := s.userRepo.FindNearby(ctx, loc.Lat, loc.Lon, 5000)
	if err != nil {
		return err
	}
	for _, user := range users {
		dist := domain.Haversine(loc, domain.Location{Lat: user.Latitude, Lon: user.Longitude})
		if dist <= user.RadiusKm {
			s.notifier.Report(ctx, &user, createdReport)
		}
	}
	return nil
}

func (s *reportService) GetNearbyReports(ctx context.Context, location string, radiusKm float64) ([]domain.Report, error) {
	return s.reportRepo.FindNearby(ctx, location, radiusKm)
}
