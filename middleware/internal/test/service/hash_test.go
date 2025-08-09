package service_test

import (
	"agnos-middleware/middleware/internal/utils"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHashPassword_Success(t *testing.T) {
	password := "testpassword123"
	
	hash, err := utils.HashPassword(password)
	
	assert.NoError(t, err)
	assert.NotEmpty(t, hash)
	assert.NotEqual(t, password, hash)
}

func TestCheckPasswordHash_Success(t *testing.T) {
	password := "testpassword123"
	hash, _ := utils.HashPassword(password)
	
	isValid := utils.CheckPasswordHash(password, hash)
	
	assert.True(t, isValid)
}

func TestCheckPasswordHash_InvalidPassword(t *testing.T) {
	password := "testpassword123"
	wrongPassword := "wrongpassword"
	hash, _ := utils.HashPassword(password)
	
	isValid := utils.CheckPasswordHash(wrongPassword, hash)
	
	assert.False(t, isValid)
}