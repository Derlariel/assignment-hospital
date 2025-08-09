package models

import (
	"time"

	"github.com/google/uuid"
)

type Staff struct {
	ID           uuid.UUID `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Username     string    `json:"username" gorm:"type:varchar(255);not null"`
	PasswordHash string    `json:"-" gorm:"type:varchar(255);not null"`
	Hospital     string    `json:"hospital" gorm:"type:varchar(255);not null"`
	CreatedAt    time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt    time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

func (Staff) TableName() string {
	return "staffs"
}

type Patient struct {
	ID           string    `json:"id" gorm:"column:id;type:uuid;primaryKey;default:gen_random_uuid()"`
	FirstNameTH  *string   `json:"first_name_th" gorm:"column:first_name_th;type:varchar(255)"`
	MiddleNameTH *string   `json:"middle_name_th" gorm:"column:middle_name_th;type:varchar(255)"`
	LastNameTH   *string   `json:"last_name_th" gorm:"column:last_name_th;type:varchar(255)"`
	FirstNameEN  *string   `json:"first_name_en" gorm:"column:first_name_en;type:varchar(255)"`
	MiddleNameEN *string   `json:"middle_name_en" gorm:"column:middle_name_en;type:varchar(255)"`
	LastNameEN   *string   `json:"last_name_en" gorm:"column:last_name_en;type:varchar(255)"`
	DateOfBirth  *string   `json:"date_of_birth" gorm:"column:date_of_birth;type:date"`
	PatientHN    *string   `json:"patient_hn" gorm:"column:patient_hn;type:varchar(255)"`
	NationalID   *string   `json:"national_id" gorm:"column:national_id;type:varchar(13)"`
	PassportID   *string   `json:"passport_id" gorm:"column:passport_id;type:varchar(255)"`
	PhoneNumber  *string   `json:"phone_number" gorm:"column:phone_number;type:varchar(20)"`
	Email        *string   `json:"email" gorm:"column:email;type:varchar(255)"`
	Gender       *string   `json:"gender" gorm:"column:gender;type:char(1)"`
	Hospital     string    `json:"hospital" gorm:"column:hospital;type:varchar(255);not null"`
	CreatedAt    time.Time `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	UpdatedAt    time.Time `json:"updated_at" gorm:"column:updated_at;autoUpdateTime"`
}

func (Patient) TableName() string {
	return "patients"
}

type CreateStaffRequest struct {
	Username string `json:"username" binding:"required,min=3"`
	Password string `json:"password" binding:"required,min=6"`
	Hospital string `json:"hospital" binding:"required"`
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	Hospital string `json:"hospital" binding:"required"`
}

type SearchPatientRequest struct {
	NationalID  string  `form:"national_id"`
	PassportID  string  `form:"passport_id"`
	FirstName   string  `form:"first_name"`
	MiddleName  string  `form:"middle_name"`
	LastName    string  `form:"last_name"`
	DateOfBirth string  `form:"date_of_birth"`
	PhoneNumber string  `form:"phone_number"`
	Email       string  `form:"email"`
	PatientHN   *string `form:"patient_hn"`
}

type HospitalAPatientResponse struct {
	FirstNameTH  string `json:"first_name_th"`
	MiddleNameTH string `json:"middle_name_th"`
	LastNameTH   string `json:"last_name_th"`
	FirstNameEN  string `json:"first_name_en"`
	MiddleNameEN string `json:"middle_name_en"`
	LastNameEN   string `json:"last_name_en"`
	DateOfBirth  string `json:"date_of_birth"`
	PatientHN    string `json:"patient_hn"`
	NationalID   string `json:"national_id"`
	PassportID   string `json:"passport_id"`
	PhoneNumber  string `json:"phone_number"`
	Email        string `json:"email"`
	Gender       string `json:"gender"`
}
