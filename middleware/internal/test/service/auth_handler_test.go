package service

import (
	"agnos-middleware/middleware/handlers"
	"agnos-middleware/middleware/internal/models"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"github.com/google/uuid"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockAuthService struct {
	mock.Mock
}


func (m *MockAuthService) CreateStaff(req *models.CreateStaffRequest) (*models.Staff, error) {
	args := m.Called(req)
	staff, _ := args.Get(0).(*models.Staff)
	return staff, args.Error(1)
}

func (m *MockAuthService) Login(req *models.LoginRequest) (string, *models.Staff, error) {
	args := m.Called(req)
	token, _ := args.Get(0).(string)
	staff, _ := args.Get(1).(*models.Staff)
	return token, staff, args.Error(2)
}

func TestAuthHandler_CreateStaff_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockService := new(MockAuthService)
	handler := handlers.NewAuthHandler(mockService)

	expectedStaff := &models.Staff{
		ID:       uuid.New(),
		Username: "testuser",
		Hospital: "Hospital A",
	}
	mockService.On("CreateStaff", mock.AnythingOfType("*models.CreateStaffRequest")).Return(expectedStaff, nil)

	reqBody := models.CreateStaffRequest{
		Username: "testuser",
		Password: "password123",
		Hospital: "Hospital A",
	}
	jsonBody, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", "/staff/create", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router := gin.New()
	router.POST("/staff/create", handler.CreateStaff)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	mockService.AssertExpectations(t)
}

func TestAuthHandler_CreateStaff_ValidationError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockService := new(MockAuthService)
	handler := handlers.NewAuthHandler(mockService)

	reqBody := map[string]string{
		"username": "tu",
	}
	jsonBody, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", "/staff/create", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router := gin.New()
	router.POST("/staff/create", handler.CreateStaff)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestAuthHandler_CreateStaff_StaffExists(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockService := new(MockAuthService)
	handler := handlers.NewAuthHandler(mockService)

	mockService.On("CreateStaff", mock.AnythingOfType("*models.CreateStaffRequest")).Return(nil)

	reqBody := models.CreateStaffRequest{
		Username: "existinguser",
		Password: "password123",
		Hospital: "Hospital A",
	}
	jsonBody, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", "/staff/create", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router := gin.New()
	router.POST("/staff/create", handler.CreateStaff)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusConflict, w.Code)
	mockService.AssertExpectations(t)
}

func TestAuthHandler_Login_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockService := new(MockAuthService)
	handler := handlers.NewAuthHandler(mockService)

	expectedStaff := &models.Staff{
		ID:       uuid.New(),
		Username: "testuser",
		Hospital: "Hospital A",
	}
	expectedToken := "test-jwt-token"
	mockService.On("Login", mock.AnythingOfType("*models.LoginRequest")).Return(expectedToken, expectedStaff, nil)

	reqBody := models.LoginRequest{
		Username: "testuser",
		Password: "password123",
		Hospital: "Hospital A",
	}
	jsonBody, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", "/staff/login", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router := gin.New()
	router.POST("/staff/login", handler.Login)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	mockService.AssertExpectations(t)
}

func TestAuthHandler_Login_InvalidCredentials(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockService := new(MockAuthService)
	handler := handlers.NewAuthHandler(mockService)

	mockService.On("Login", mock.AnythingOfType("*models.LoginRequest")).Return("", nil)

	reqBody := models.LoginRequest{
		Username: "wronguser",
		Password: "wrongpassword",
		Hospital: "Hospital A",
	}
	jsonBody, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", "/staff/login", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router := gin.New()
	router.POST("/staff/login", handler.Login)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	mockService.AssertExpectations(t)
}
