package http

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/alandavd/calart/calartapi/internal/application"
	"github.com/alandavd/calart/calartapi/internal/domain"
	"github.com/alandavd/calart/calartapi/internal/ports"
)

type reportHandler struct {
	service application.ReportService
	repo    ports.ReportRepository
}

func NewReportHandler(service application.ReportService, repo ports.ReportRepository) *reportHandler {
	return &reportHandler{
		service: service,
		repo:    repo,
	}
}

func (h *reportHandler) RegisterRoutes(r *gin.Engine) {
	r.POST("/reports", h.CreateReport)
	r.GET("/reports/:id", h.FindByID)
	r.GET("/reports", h.GetNearbyReports)
}

func (h *reportHandler) CreateReport(c *gin.Context) {
	var req struct {
		DogID    string `json:"dog_id"`
		Type     string `json:"type"`
		Location string `json:"location"`
		Details  string `json:"details"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.DogID == "" || req.Type == "" || req.Location == "" || req.Details == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "all fields are required"})
		return
	}
	dogID, err := uuid.Parse(req.DogID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid dog ID"})
		return
	}
	report := &domain.Report{
		DogID:    dogID,
		Type:     domain.ReportType(req.Type),
		Location: req.Location,
		Details:  req.Details,
		Status:   "active",
		Date:     time.Now().UTC(),
	}
	if err := h.service.RegisterReport(c.Request.Context(), report); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, report)
}

func (h *reportHandler) GetNearbyReports(c *gin.Context) {
	location := c.Query("location")
	radiusKmStr := c.DefaultQuery("radius_km", "5")
	var radiusKm float64
	if _, err := fmt.Sscanf(radiusKmStr, "%f", &radiusKm); err != nil {
		radiusKm = 5
	}
	reports, err := h.service.GetNearbyReports(c.Request.Context(), location, radiusKm)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, reports)
}

func (h *reportHandler) FindByID(c *gin.Context) {
	rawID := c.Param("id")
	if rawID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id is required"})
		return
	}
	reportID, err := uuid.Parse(rawID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid ID format"})
		return
	}
	report, err := h.repo.FindByID(c.Request.Context(), reportID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, report)
}
