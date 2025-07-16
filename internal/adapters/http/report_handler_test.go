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
	"github.com/google/uuid"
)

func TestReportHandler_CreateReport(t *testing.T) {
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
				"dog_id": "69359037-9599-48e7-b8f2-48393c019135", "type": "lost", "location": "19.4326,-99.1332", "details": "Se perdió cerca del parque",
			},
			mockSaveError:  nil,
			expectedStatus: http.StatusCreated,
			shouldCallSave: true,
		},
		{
			name:           "bad request (missing required fields)",
			requestBody:    map[string]interface{}{"dog_id": ""},
			mockSaveError:  nil,
			expectedStatus: http.StatusBadRequest,
			shouldCallSave: false,
		},
		{
			name: "save error",
			requestBody: map[string]interface{}{
				"dog_id": "69359037-9599-48e7-b8f2-48393c019135", "type": "lost", "location": "19.4326,-99.1332", "details": "Se perdió cerca del parque",
			},
			mockSaveError:  assert.AnError,
			expectedStatus: http.StatusInternalServerError,
			shouldCallSave: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(mocks.ReportService)
			h := &reportHandler{service: mockService}
			r := gin.Default()
			h.RegisterRoutes(r)

			body, _ := json.Marshal(tt.requestBody)
			if tt.shouldCallSave {
				if tt.mockSaveError != nil {
					mockService.On("RegisterReport", mock.Anything, mock.AnythingOfType("*domain.Report")).Return(&domain.Report{}, nil)
				} else {
					mockService.On("RegisterReport", mock.Anything, mock.AnythingOfType("*domain.Report")).Return(nil, tt.mockSaveError)
				}
			}

			req, _ := http.NewRequest(http.MethodPost, "/reports", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			if tt.shouldCallSave {
				mockService.AssertCalled(t, "RegisterReport", mock.Anything, mock.AnythingOfType("*domain.Report"))
			} else {
				mockService.AssertNotCalled(t, "RegisterReport", mock.Anything, mock.Anything)
			}
		})
	}
}

func TestReportHandler_GetNearbyReports(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tests := []struct {
		name           string
		query          string
		mockReports    []domain.Report
		mockError      error
		expectedStatus int
	}{
		{
			name:           "success",
			query:          "?location=19.4326,-99.1332&radius_km=10",
			mockReports:    []domain.Report{{ID: uuid.New(), Type: "lost"}},
			mockError:      nil,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "service error",
			query:          "?location=19.4326,-99.1332&radius_km=10",
			mockReports:    nil,
			mockError:      assert.AnError,
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(mocks.ReportService)
			h := &reportHandler{service: mockService}
			r := gin.Default()
			h.RegisterRoutes(r)

			if tt.mockError == nil {
				mockService.On("GetNearbyReports", mock.Anything, mock.AnythingOfType("string"), mock.AnythingOfType("float64")).Return(tt.mockReports, nil)
			} else {
				mockService.On("GetNearbyReports", mock.Anything, mock.AnythingOfType("string"), mock.AnythingOfType("float64")).Return(nil, tt.mockError)
			}

			req, _ := http.NewRequest(http.MethodGet, "/reports"+tt.query, nil)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}
