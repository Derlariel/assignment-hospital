package middleware

import (
	"agnos-middleware/middleware/internal/utils"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, utils.ErrorResponse("Authorization header required", nil))
			c.Abort()
			return
		}

		tokenParts := strings.Split(authHeader, " ")
		if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, utils.ErrorResponse("Invalid authorization header format", nil))
			c.Abort()
			return
		}

		tokenString := tokenParts[1]

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(jwtSecret), nil
		})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, utils.ErrorResponse("Invalid token", nil))
			c.Abort()
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.JSON(http.StatusUnauthorized, utils.ErrorResponse("Invalid token claims", nil))
			c.Abort()
			return
		}

		staffID, exists := claims["staff_id"]
		if !exists {
			c.JSON(http.StatusUnauthorized, utils.ErrorResponse("Staff ID not found in token", nil))
			c.Abort()
			return
		}

		hospital, exists := claims["hospital"]
		if !exists {
			c.JSON(http.StatusUnauthorized, utils.ErrorResponse("Hospital information not found in token", nil))
			c.Abort()
			return
		}

		c.Set("staff_id", staffID)
		c.Set("hospital", hospital)
		
		c.Next()
	}
}