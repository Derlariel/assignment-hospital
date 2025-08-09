package handlers

import (
	"agnos-middleware/middleware/internal/models"
	"agnos-middleware/middleware/internal/utils"
	"agnos-middleware/middleware/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type PatientHandler struct {
	patientService *services.PatientService
}

func NewPatientHandler(patientService *services.PatientService) *PatientHandler {
	return &PatientHandler{patientService: patientService}
}

func (h *PatientHandler) SearchPatients(c *gin.Context) {
	staffID, exists := c.Get("staff_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, utils.ErrorResponse("Authentication required", nil))
		return
	}

	hospital, exists := c.Get("hospital")
	if !exists {
		c.JSON(http.StatusUnauthorized, utils.ErrorResponse("Hospital information missing", nil))
		return
	}

	var searchReq models.SearchPatientRequest
	if err := c.ShouldBindQuery(&searchReq); err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid search parameters", []string{err.Error()}))
		return
	}

	id := c.Param("id")
	if id != "" {
		searchReq.PatientHN = &id
	}

	patients, err := h.patientService.SearchPatients(&searchReq, hospital.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Search failed", []string{err.Error()}))
		return
	}

	data := map[string]interface{}{
		"patients": patients,
		"count":    len(patients),
		"staff_id": staffID,
		"hospital": hospital,
	}

	c.JSON(http.StatusOK, utils.SuccessResponse("Patients found", data))
}

func (h *PatientHandler) isEmptySearch(req *models.SearchPatientRequest) bool {
	return req.NationalID == "" && req.PassportID == "" && req.FirstName == "" &&
		req.MiddleName == "" && req.LastName == "" && req.DateOfBirth == "" &&
		req.PhoneNumber == "" && req.Email == ""
}

func (h *PatientHandler) GetAllPatients(c *gin.Context) {
	hospital, exists := c.Get("hospital")
	if !exists {
		c.JSON(http.StatusUnauthorized, utils.ErrorResponse("Hospital information missing", nil))
		return
	}

	patients, err := h.patientService.GetAllPatients()
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to get patients", []string{err.Error()}))
		return
	}

	data := map[string]interface{}{
		"patients": patients,
		"count":    len(patients),
		"hospital": hospital,
	}

	c.JSON(http.StatusOK, utils.SuccessResponse("Patients retrieved successfully", data))
}
