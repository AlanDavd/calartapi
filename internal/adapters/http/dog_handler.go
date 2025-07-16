package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/alandavd/calart/calartapi/internal/domain"
	"github.com/alandavd/calart/calartapi/internal/ports"
)

type dogHandler struct {
	repo ports.DogRepository
}

func NewDogHandler(repo ports.DogRepository) *dogHandler {
	return &dogHandler{repo: repo}
}

func (h *dogHandler) RegisterRoutes(r *gin.Engine) {
	r.POST("/dogs", h.CreateDog)
	r.GET("/dogs/:id", h.FindByID)
}

func (h *dogHandler) CreateDog(c *gin.Context) {
	var req struct {
		Name        string `json:"name"`
		Breed       string `json:"breed"`
		Description string `json:"description"`
		PhotoURL    string `json:"photo_url"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.Name == "" || req.Breed == "" || req.Description == "" { // || req.PhotoURL == ""
		c.JSON(http.StatusBadRequest, gin.H{"error": "all fields are required"})
		return
	}
	dog := &domain.Dog{
		Name:        req.Name,
		Breed:       req.Breed,
		Description: req.Description,
		PhotoURL:    "test.png",
	}
	createdDog, err := h.repo.Save(c.Request.Context(), dog)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, createdDog)
}

func (h *dogHandler) FindByID(c *gin.Context) {
	rawID := c.Param("id")
	if rawID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "all fields are required"})
		return
	}
	dogID, err := uuid.Parse(rawID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid ID format"})
		return
	}
	dog, err := h.repo.FindByID(c.Request.Context(), dogID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, dog)
}
