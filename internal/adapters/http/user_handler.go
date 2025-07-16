package http

import (
	"net/http"

	"github.com/alandavd/calart/calartapi/internal/domain"
	"github.com/alandavd/calart/calartapi/internal/ports"
	"github.com/gin-gonic/gin"
)

type userHandler struct {
	repo ports.UserRepository
}

func NewUserHandler(repo ports.UserRepository) *userHandler {
	return &userHandler{repo: repo}
}

func (h *userHandler) RegisterRoutes(r *gin.Engine) {
	r.POST("/users", h.CreateUser)
	r.GET("/users", h.Find)
}

func (h *userHandler) CreateUser(c *gin.Context) {
	var req struct {
		Name      string  `json:"name"`
		Email     string  `json:"email"`
		Phone     string  `json:"phone"`
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
		RadiusKm  float64 `json:"radius_km"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.Name == "" || req.Email == "" || req.Phone == "" || req.Latitude == 0 || req.Longitude == 0 || req.RadiusKm == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "all fields are required"})
		return
	}
	user := &domain.User{
		Name:      req.Name,
		Email:     req.Email,
		Phone:     req.Phone,
		Latitude:  req.Latitude,
		Longitude: req.Longitude,
		RadiusKm:  req.RadiusKm,
	}
	createdUser, err := h.repo.Save(c.Request.Context(), user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, createdUser)
}

func (h *userHandler) Find(c *gin.Context) {
	name := c.Query("name")
	email := c.Query("email")
	if name == "" || email == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "all fields are required"})
		return
	}
	user, err := h.repo.Find(c.Request.Context(), name, email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, user)
}
