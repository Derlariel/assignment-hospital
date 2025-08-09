package main

import (
	"agnos-middleware/middleware/internal/config"
	"agnos-middleware/middleware/internal/database"
	"agnos-middleware/middleware/handlers"
	"agnos-middleware/middleware/repositories"
	"agnos-middleware/middleware/services"
	"agnos-middleware/middleware/internal/router"
	"log"

)

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	staffRepo := repositories.NewStaffRepository(db)
	patientRepo := repositories.NewPatientRepository(db)

	authService := services.NewAuthService(staffRepo, cfg.JWTSecret)
	patientService := services.NewPatientService(patientRepo, cfg.HospitalAAPIURL)

	authHandler := handlers.NewAuthHandler(authService)
	patientHandler := handlers.NewPatientHandler(patientService)

	router := router.SetupRouter(cfg, authHandler, patientHandler)

	log.Printf("Server starting on port %s", cfg.AppPort)
	if err := router.Run(":" + cfg.AppPort); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

