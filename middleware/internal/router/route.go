package router

import (
	"agnos-middleware/middleware/internal/config"
	"agnos-middleware/middleware/handlers"
	"agnos-middleware/middleware/internal/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRouter(cfg *config.Config, authHandler *handlers.AuthHandler, patientHandler *handlers.PatientHandler) *gin.Engine {
	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "healthy"})
	})

	v1 := router.Group("/api/v1")
	{
		v1.POST("/staff/create", authHandler.CreateStaff)
		v1.POST("/staff/login", authHandler.Login)

		protected := v1.Group("")
		protected.Use(middleware.AuthMiddleware(cfg.JWTSecret))
		{
			protected.GET("/patient/search/:id", patientHandler.SearchPatients)
			protected.GET("/patient", patientHandler.GetAllPatients)
		}
	}

	return router 
}