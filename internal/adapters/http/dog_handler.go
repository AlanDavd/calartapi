package http

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/alandavd/calart/calartapi/internal/domain"
	"github.com/alandavd/calart/calartapi/internal/ports"
)

type dogHandler struct {
	repo         ports.DogRepository
	imageService ports.ImageRepository
}

func NewDogHandler(repo ports.DogRepository, imageService ports.ImageRepository) *dogHandler {
	return &dogHandler{repo: repo, imageService: imageService}
}

func (h *dogHandler) RegisterRoutes(r *gin.Engine) {
	r.POST("/dogs", h.CreateDog)
	r.GET("/dogs/:id", h.FindByID)
}

func (h *dogHandler) CreateDog(c *gin.Context) {
	name := c.PostForm("name")
	breed := c.PostForm("breed")
	description := c.PostForm("description")

	if name == "" || breed == "" || description == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "all fields are required"})
		return
	}

	file, err := c.FormFile("photo")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "photo is required"})
		return
	}

	filename, err := h.imageService.UploadImage(file)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	dog := &domain.Dog{
		Name:        name,
		Breed:       breed,
		Description: description,
		PhotoURL:    filename,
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
	dog.PhotoURL = h.buildFullURL(c, dog.PhotoURL)
	c.JSON(http.StatusOK, dog)
}

func (h *dogHandler) buildFullURL(c *gin.Context, filename string) string {
	scheme := "http"
	if c.Request.TLS != nil {
		scheme = "https"
	}
	host := c.Request.Host
	photoURL := fmt.Sprintf("%s://%s/images/%s", scheme, host, filename)

	return photoURL
}
