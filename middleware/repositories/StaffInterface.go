package repositories

import "agnos-middleware/middleware/internal/models"

type StaffRepositoryInterface interface {
	Create(staff *models.Staff) (*models.Staff, error)
	GetByUsernameAndHospital(username, hospital string) (*models.Staff, error)
	GetByID(id string) (*models.Staff, error)
}