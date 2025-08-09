package services

import (
	"agnos-middleware/middleware/internal/models"
	"agnos-middleware/middleware/repositories"
	"encoding/json"
	"fmt"
	"net/http"
)

type PatientService struct {
	patientRepo    *repositories.PatientRepository
	hospitalAPIURL string
	httpClient     *http.Client
}

func NewPatientService(patientRepo *repositories.PatientRepository, hospitalAPIURL string) *PatientService {
	return &PatientService{
		patientRepo:    patientRepo,
		hospitalAPIURL: hospitalAPIURL,
		httpClient:     &http.Client{},
	}
}

func (s *PatientService) SearchPatients(req *models.SearchPatientRequest, hospital string) ([]models.Patient, error) {
	baseURL := s.hospitalAPIURL
	if hospital == "hospital-a" {
		baseURL = "http://mock:9001/api/v1"
	}

	if req.PatientHN == nil || *req.PatientHN == "" {
		return nil, fmt.Errorf("patient HN is required for hospital-a search")
	}
	fullURL := fmt.Sprintf("%s/patient/search/%s", baseURL, *req.PatientHN)

	resp, err := s.httpClient.Get(fullURL)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("hospital API returned status %d", resp.StatusCode)
	}

	var hospitalResponse map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&hospitalResponse); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	patient := models.Patient{
		PatientHN:    ptrStringOrNil(hospitalResponse["hn"]),
		FirstNameTH:  ptrStringOrNil(hospitalResponse["first_name_th"]),
		MiddleNameTH: ptrStringOrNil(hospitalResponse["middle_name_th"]),
		LastNameTH:   ptrStringOrNil(hospitalResponse["last_name_th"]),
		FirstNameEN:  ptrStringOrNil(hospitalResponse["first_name_en"]),
		MiddleNameEN: ptrStringOrNil(hospitalResponse["middle_name_en"]),
		LastNameEN:   ptrStringOrNil(hospitalResponse["last_name_en"]),
		DateOfBirth:  ptrStringOrNil(hospitalResponse["date_of_birth"]),
		NationalID:   ptrStringOrNil(hospitalResponse["national_id"]),
		PassportID:   ptrStringOrNil(hospitalResponse["passport_id"]),
		PhoneNumber:  ptrStringOrNil(hospitalResponse["phone_number"]),
		Email:        ptrStringOrNil(hospitalResponse["email"]),
		Gender:       ptrStringOrNil(hospitalResponse["gender"]),
		Hospital:     hospital,
	}

	return []models.Patient{patient}, nil
}

func ptrStringOrNil(v interface{}) *string {
	if s, ok := v.(string); ok {
		return &s
	}
	return nil
}

func ptrString(s string) *string { return &s }

// func ptrInt(i float64) *int {
// 	v := int(i)
// 	return &v
// }

func (s *PatientService) GetAllPatients() ([]models.Patient, error) {
	fullURL := fmt.Sprintf("%s/patient", s.hospitalAPIURL)

	resp, err := s.httpClient.Get(fullURL)
	if err != nil {
		return nil, fmt.Errorf("failed to get patients: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("hospital API returned status %d", resp.StatusCode)
	}

	var hospitalResponse []models.HospitalAPatientResponse
	if err := json.NewDecoder(resp.Body).Decode(&hospitalResponse); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	var patients []models.Patient
	for _, hr := range hospitalResponse {
		patient := models.Patient{
			FirstNameTH:  &hr.FirstNameTH,
			MiddleNameTH: &hr.MiddleNameTH,
			LastNameTH:   &hr.LastNameTH,
			FirstNameEN:  &hr.FirstNameEN,
			MiddleNameEN: &hr.MiddleNameEN,
			LastNameEN:   &hr.LastNameEN,
			DateOfBirth:  &hr.DateOfBirth,
			PatientHN:    &hr.PatientHN,
			NationalID:   &hr.NationalID,
			PassportID:   &hr.PassportID,
			PhoneNumber:  &hr.PhoneNumber,
			Email:        &hr.Email,
			Gender:       &hr.Gender,
			Hospital:     "hospital-a",
		}
		patients = append(patients, patient)
	}

	return patients, nil
}
