package services

import ("agnos-middleware/middleware/internal/models")

type AuthServiceInterface interface {
	CreateStaff(req *models.CreateStaffRequest) (*models.Staff, error)
	Login(req *models.LoginRequest) (string, *models.Staff, error)
}