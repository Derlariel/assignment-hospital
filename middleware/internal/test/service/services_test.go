package service

import (
	"agnos-middleware/middleware/internal/models"
	"agnos-middleware/middleware/services"
	"testing"
	"time"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockStaffRepository struct {
	mock.Mock
}

func (m *MockStaffRepository) Create(staff *models.Staff) (*models.Staff, error) {
	args := m.Called(staff)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Staff), args.Error(1)
}

func (m *MockStaffRepository) GetByUsernameAndHospital(username, hospital string) (*models.Staff, error) {
	args := m.Called(username, hospital)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Staff), args.Error(1)
}

func (m *MockStaffRepository) GetByID(id uuid.UUID) (*models.Staff, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Staff), args.Error(1)
}

func TestAuthService_CreateStaff_Success(t *testing.T) {
	mockRepo := new(MockStaffRepository)
	authService := services.NewAuthService(mockRepo, "C7448204253832C4863EA5FC8186A8D630DCCDDE469F3C25142E7365D0CCE425")

	mockRepo.On("GetByUsernameAndHospital", "newuser", "Hospital A").Return(nil, nil)

	expectedStaff := &models.Staff{
		ID:        uuid.New(),
		Username:  "newuser",
		Hospital:  "Hospital A",
		CreatedAt: time.Now(),
	}
	mockRepo.On("Create", mock.AnythingOfType("*models.Staff")).Return(expectedStaff, nil)

	req := &models.CreateStaffRequest{
		Username: "newuser",
		Password: "password123",
		Hospital: "Hospital A",
	}

	staff, err := authService.CreateStaff(req) 

	assert.NoError(t, err)
	assert.NotNil(t, staff)
	assert.Equal(t, "newuser", staff.Username)
	mockRepo.AssertExpectations(t)
}

func TestAuthService_CreateStaff_StaffExists(t *testing.T) {
	mockRepo := new(MockStaffRepository)
	authService := services.NewAuthService(mockRepo, "C7448204253832C4863EA5FC8186A8D630DCCDDE469F3C25142E7365D0CCE425")

	existingStaff := &models.Staff{
		ID:       uuid.New(),
		Username: "existinguser",
		Hospital: "Hospital A",
	}
	mockRepo.On("GetByUsernameAndHospital", "existinguser", "Hospital A").Return(existingStaff, nil)

	req := &models.CreateStaffRequest{
		Username: "existinguser",
		Password: "password123",
		Hospital: "Hospital A",
	}

	staff, err := authService.CreateStaff(req)  

	assert.Error(t, err)
	assert.Nil(t, staff)
	assert.Equal(t, "username already exists", err.Error())
	mockRepo.AssertExpectations(t)
}
