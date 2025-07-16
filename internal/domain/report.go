package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ReportType string

const (
	Lost  ReportType = "lost"
	Found ReportType = "found"
)

type Report struct {
	ID        uuid.UUID      `gorm:"type:uuid;primaryKey"`
	DogID     uuid.UUID      `gorm:"type:uuid;not null"`
	Type      ReportType     `gorm:"not null"`
	Location  string         `gorm:"not null"`
	Date      time.Time      `gorm:"not null"`
	Details   string         `gorm:"not null"`
	Status    string         `gorm:"not null"`
	CreatedAt time.Time      `gorm:"autoCreateTime"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime"`
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

func (r *Report) BeforeCreate(tx *gorm.DB) (err error) {
	if r.ID == uuid.Nil {
		r.ID = uuid.New()
	}
	return nil
}
