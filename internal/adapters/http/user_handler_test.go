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

func TestUserHandler_CreateUser(t *testing.T) {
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
				"name": "Alice", "email": "alice@example.com", "phone": "+1234567890", "latitude": 10.0, "longitude": 20.0, "radius_km": 5.0,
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
				"name": "Alice", "email": "alice@example.com", "phone": "+1234567890", "latitude": 10.0, "longitude": 20.0, "radius_km": 5.0,
			},
			mockSaveError:  assert.AnError,
			expectedStatus: http.StatusInternalServerError,
			shouldCallSave: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(mocks.UserRepository)
			h := &userHandler{repo: mockRepo}
			r := gin.Default()
			h.RegisterRoutes(r)

			body, _ := json.Marshal(tt.requestBody)
			if tt.shouldCallSave {
				if tt.mockSaveError != nil {
					mockRepo.On("Save", mock.Anything, mock.AnythingOfType("*domain.User")).Return(nil, tt.mockSaveError)
				} else {
					mockRepo.On("Save", mock.Anything, mock.AnythingOfType("*domain.User")).Return(&domain.User{}, nil)
				}
			}

			req, _ := http.NewRequest(http.MethodPost, "/users", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			if tt.shouldCallSave {
				mockRepo.AssertCalled(t, "Save", mock.Anything, mock.AnythingOfType("*domain.User"))
			} else {
				mockRepo.AssertNotCalled(t, "Save", mock.Anything, mock.Anything)
			}
		})
	}
}
