package handlers

import (
	"agnos-middleware/middleware/internal/models"
	"agnos-middleware/middleware/services"
	"agnos-middleware/middleware/internal/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService services.AuthServiceInterface
}

func NewAuthHandler(authService services.AuthServiceInterface) *AuthHandler {
	return &AuthHandler{authService: authService}
}

func (h *AuthHandler) CreateStaff(c *gin.Context) {
	var req models.CreateStaffRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid request data", []string{err.Error()}))
		return
	}

	_, err := h.authService.CreateStaff(&req)
	if err != nil {
		if err.Error() == "username already exists" {
			c.JSON(http.StatusConflict, utils.ErrorResponse("Username already exists", nil))
			return
		}
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to create staff", []string{err.Error()}))
		return
	}

	c.JSON(http.StatusCreated, utils.SuccessResponse("Staff created successfully", nil))
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid request data", []string{err.Error()}))
		return
	}

	token, _, err := h.authService.Login(&req)
	if err != nil {
		c.JSON(http.StatusUnauthorized, utils.ErrorResponse("Invalid credentials", nil))
		return
	}

	data := map[string]interface{}{
		"token":    token,
		"username": req.Username,
		"hospital": req.Hospital,
	}

	c.JSON(http.StatusOK, utils.SuccessResponse("Login successful", data))
}
