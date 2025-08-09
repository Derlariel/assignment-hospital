package services

import (
	"agnos-middleware/middleware/internal/models"
	"agnos-middleware/middleware/internal/utils"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type StaffRepositoryInterface interface {
	Create(staff *models.Staff) (*models.Staff, error)
	GetByUsernameAndHospital(username, hospital string) (*models.Staff, error)
	GetByID(id uuid.UUID) (*models.Staff, error)
}

type AuthService struct {
	staffRepo StaffRepositoryInterface
	jwtSecret string
}

func NewAuthService(repo StaffRepositoryInterface, jwtSecret string) *AuthService {
	return &AuthService{
		staffRepo: repo,
		jwtSecret: jwtSecret,
	}
}

func (s *AuthService) CreateStaff(req *models.CreateStaffRequest) (*models.Staff, error) {
	existingStaff, _ := s.staffRepo.GetByUsernameAndHospital(req.Username, req.Hospital)
	if existingStaff != nil {
		return nil, errors.New("username already exists")
	}

	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	staff := &models.Staff{
		Username:     req.Username,
		PasswordHash: hashedPassword,
		Hospital:     req.Hospital,
	}

	createdStaff, err := s.staffRepo.Create(staff)
	if err != nil {
		return nil, err
	}

	return createdStaff, nil
}

func (s *AuthService) Login(req *models.LoginRequest) (string, *models.Staff, error) {
	staff, err := s.staffRepo.GetByUsernameAndHospital(req.Username, req.Hospital)
	if err != nil {
		return "", nil, errors.New("invalid credentials")
	}

	if staff.Hospital != req.Hospital {
		return "", nil, errors.New("invalid hospital")
	}

	if !utils.CheckPasswordHash(req.Password, staff.PasswordHash) {
		return "", nil, errors.New("invalid credentials")
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"staff_id": staff.ID.String(),
		"username": staff.Username,
		"hospital": staff.Hospital,
		"exp":      time.Now().Add(time.Hour * 24).Unix(),
		"iat":      time.Now().Unix(),
	})

	tokenString, err := token.SignedString([]byte(s.jwtSecret))
	if err != nil {
		return "", nil, err
	}

	return tokenString, staff, nil
}

func (s *AuthService) ValidateToken(tokenString string) (*models.Staff, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("invalid signing method")
		}
		return []byte(s.jwtSecret), nil
	})

	if err != nil || !token.Valid {
		return nil, errors.New("invalid token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("invalid token claims")
	}

	staffIDStr, ok := claims["staff_id"].(string)
	if !ok {
		return nil, errors.New("invalid staff ID in token")
	}

	staffID, err := uuid.Parse(staffIDStr)
	if err != nil {
		return nil, errors.New("invalid UUID format")
	}

	staff, err := s.staffRepo.GetByID(staffID)
	if err != nil {
		return nil, errors.New("staff not found")
	}

	return staff, nil
}
