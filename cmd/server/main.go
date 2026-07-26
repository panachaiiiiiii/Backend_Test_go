package main

import (
	"log"

	"backendTest/internal/config"
	"backendTest/internal/repository"
	"backendTest/internal/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.LoadConfig()

	db, err := repository.NewDB(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	if err := repository.AutoMigrate(db); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	r := gin.Default()

	container := routes.NewDependencyContainer(db, struct {
		JWTSecret      string
		HospitalAPIURL string
	}{
		JWTSecret:      cfg.JWTSecret,
		HospitalAPIURL: cfg.HospitalAPIURL,
	})

	routes.SetupRoutes(r, container.StaffHandler, container.PatientHandler, container.AuthMiddleware)

	// Start server
	log.Printf("Server is running on port %s...", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
