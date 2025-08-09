package utils_test

import (
	"agnos-middleware/middleware/internal/utils"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestGenerateJWT_Success(t *testing.T) {
	secret := "test-secret"
	staffID := "test-staff-id"
	hospital := "Hospital A"
	username := "testuser"
	expiration := time.Hour * 24

	token, err := utils.GenerateJWT(staffID, hospital, username, secret, expiration)

	assert.NoError(t, err)
	assert.NotEmpty(t, token)
}

func TestValidateJWT_Success(t *testing.T) {
	secret := "test-secret"
	staffID := "test-staff-id"
	hospital := "Hospital A"
	username := "testuser"
	expiration := time.Hour * 24

	token, _ := utils.GenerateJWT(staffID, hospital, username, secret, expiration)

	claims, err := utils.ValidateJWT(token, secret)

	assert.NoError(t, err)
	assert.NotNil(t, claims)
	assert.Equal(t, staffID, claims.StaffID)
	assert.Equal(t, hospital, claims.Hospital)
	assert.Equal(t, username, claims.Username)
}

func TestValidateJWT_InvalidToken(t *testing.T) {
	secret := "test-secret"
	invalidToken := "invalid.token.here"

	claims, err := utils.ValidateJWT(invalidToken, secret)

	assert.Error(t, err)
	assert.Nil(t, claims)
}