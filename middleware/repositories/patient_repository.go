package repositories

import (
	"agnos-middleware/middleware/internal/models"
	"time"

	"gorm.io/gorm"
	"github.com/google/uuid"
)

type PatientRepository struct {
	db *gorm.DB
}

func NewPatientRepository(db *gorm.DB) *PatientRepository {
	return &PatientRepository{db: db}
}

func (r *PatientRepository) Create(patient *models.Patient) (*models.Patient, error) {
	patient.ID = uuid.New().String()
	patient.CreatedAt = time.Now()
	patient.UpdatedAt = time.Now()

	if err := r.db.Create(patient).Error; err != nil {
		return nil, err
	}
	return patient, nil
}

func (r *PatientRepository) Search(req *models.SearchPatientRequest, hospital string) ([]*models.Patient, error) {
	var patients []*models.Patient
	query := r.db.Model(&models.Patient{}).Where("hospital = ?", hospital)

	if req.NationalID != "" {
		query = query.Where("national_id = ?", req.NationalID)
	}
	if req.PassportID != "" {
		query = query.Where("passport_id = ?", req.PassportID)
	}
	if req.FirstName != "" {
		query = query.Where("first_name_en ILIKE ? OR first_name_th ILIKE ?", "%"+req.FirstName+"%", "%"+req.FirstName+"%")
	}
	if req.MiddleName != "" {
		query = query.Where("middle_name_en ILIKE ? OR middle_name_th ILIKE ?", "%"+req.MiddleName+"%", "%"+req.MiddleName+"%")
	}
	if req.LastName != "" {
		query = query.Where("last_name_en ILIKE ? OR last_name_th ILIKE ?", "%"+req.LastName+"%", "%"+req.LastName+"%")
	}
	if req.DateOfBirth != "" {
		query = query.Where("date_of_birth = ?", req.DateOfBirth)
	}
	if req.PhoneNumber != "" {
		query = query.Where("phone_number = ?", req.PhoneNumber)
	}
	if req.Email != "" {
		query = query.Where("email ILIKE ?", "%"+req.Email+"%")
	}

	err := query.Order("created_at desc").Limit(100).Find(&patients).Error
	if err != nil {
		return nil, err
	}

	return patients, nil
}

func (r *PatientRepository) GetAll() ([]*models.Patient, error) {
	var patients []*models.Patient
	err := r.db.Order("created_at desc").Find(&patients).Error
	if err != nil {
		return nil, err
	}
	return patients, nil
}
