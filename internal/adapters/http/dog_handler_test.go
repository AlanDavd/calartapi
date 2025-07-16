package http

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/alandavd/calart/calartapi/internal/domain"
	"github.com/alandavd/calart/calartapi/internal/mocks"
)

func TestDogHandler_CreateDog(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tests := []struct {
		name           string
		requestBody    map[string]interface{}
		mockSaveError  error
		expectedStatus int
		shouldCallSave bool
	}{
		{
			name: "success",
			requestBody: map[string]interface{}{
				"name": "Firulais", "breed": "Labrador", "description": "Friendly dog", "photo_url": "http://example.com/photo.jpg",
			},
			mockSaveError:  nil,
			expectedStatus: http.StatusCreated,
			shouldCallSave: true,
		},
		{
			name:           "bad request (missing required fields)",
			requestBody:    map[string]interface{}{"name": ""},
			mockSaveError:  nil,
			expectedStatus: http.StatusBadRequest,
			shouldCallSave: false,
		},
		{
			name: "save error",
			requestBody: map[string]interface{}{
				"name": "Firulais", "breed": "Labrador", "description": "Friendly dog", "photo_url": "http://example.com/photo.jpg",
			},
			mockSaveError:  assert.AnError,
			expectedStatus: http.StatusInternalServerError,
			shouldCallSave: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(mocks.DogRepository)
			h := &dogHandler{repo: mockRepo}
			r := gin.Default()
			h.RegisterRoutes(r)

			body, _ := json.Marshal(tt.requestBody)
			if tt.shouldCallSave {
				if tt.mockSaveError != nil {
					mockRepo.On("Save", mock.Anything, mock.AnythingOfType("*domain.Dog")).Return(nil, tt.mockSaveError)
				} else {
					mockRepo.On("Save", mock.Anything, mock.AnythingOfType("*domain.Dog")).Return(&domain.Dog{}, nil)
				}
			}

			req, _ := http.NewRequest(http.MethodPost, "/dogs", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			if tt.shouldCallSave {
				mockRepo.AssertCalled(t, "Save", mock.Anything, mock.AnythingOfType("*domain.Dog"))
			} else {
				mockRepo.AssertNotCalled(t, "Save", mock.Anything, mock.Anything)
			}
		})
	}
}
