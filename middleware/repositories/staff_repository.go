package repositories

import (
	"agnos-middleware/middleware/internal/models"
	"time"

	"gorm.io/gorm"
	"github.com/google/uuid"
)

type StaffRepository struct {
	db *gorm.DB
}

func NewStaffRepository(db *gorm.DB) *StaffRepository {
	return &StaffRepository{db: db}
}

func (r *StaffRepository) Create(staffs *models.Staff) (*models.Staff, error) {
	staffs.ID = uuid.New()
	staffs.CreatedAt = time.Now()
	staffs.UpdatedAt = time.Now()

	if err := r.db.Create(staffs).Error; err != nil {
		return nil, err
	}
	return staffs, nil
}

func (r *StaffRepository) GetByUsernameAndHospital(username, hospital string) (*models.Staff, error) {
	var staffs models.Staff
	err := r.db.Where("username = ? AND hospital = ?", username, hospital).First(&staffs).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &staffs, nil
}

func (r *StaffRepository) GetByID(id uuid.UUID) (*models.Staff, error) {
	var staffs models.Staff
	err := r.db.Where("id = ?", id).First(&staffs).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &staffs, nil
}
