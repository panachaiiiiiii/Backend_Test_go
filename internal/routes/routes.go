package routes

import (
	"backendTest/internal/auth"
	"backendTest/internal/client"
	"backendTest/internal/handler"
	"backendTest/internal/middleware"
	"backendTest/internal/repository"
	"backendTest/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRoutes(
	r *gin.Engine,
	staffHandler handler.StaffHandler,
	patientHandler handler.PatientHandler,
	authMiddleware gin.HandlerFunc,
) {
	api := r.Group("/api/v1")

	// Public routes
	public := api.Group("/")
	{
		public.POST("/staff/create", staffHandler.CreateStaff)
		public.POST("/staff/login", staffHandler.LoginStaff)
	}

	// Protected routes
	protected := api.Group("/")
	protected.Use(authMiddleware)
	{
		protected.POST("/patient/search", patientHandler.SearchPatient)
	}
}

func NewDependencyContainer(
	db *gorm.DB,
	cfg struct {
		JWTSecret      string
		HospitalAPIURL string
	},
) struct {
	StaffHandler   handler.StaffHandler
	PatientHandler handler.PatientHandler
	AuthMiddleware gin.HandlerFunc
} {
	// Initialize auth
	auth.InitJWT(cfg.JWTSecret)

	// Repositories
	staffRepo := repository.NewStaffRepository(db)
	patientRepo := repository.NewPatientRepository(db)

	// Services
	authService := service.NewAuthService(staffRepo)
	patientService := service.NewPatientService(patientRepo)

	// Handlers
	staffHandler := handler.NewStaffHandler(authService)
	hospitalClient := client.NewHospitalAClient(cfg.HospitalAPIURL)
	patientHandler := handler.NewPatientHandler(patientService, patientRepo, cfg.HospitalAPIURL, hospitalClient)

	// Middleware
	authMiddleware := middleware.AuthMiddleware()

	return struct {
		StaffHandler   handler.StaffHandler
		PatientHandler handler.PatientHandler
		AuthMiddleware gin.HandlerFunc
	}{
		StaffHandler:   staffHandler,
		PatientHandler: patientHandler,
		AuthMiddleware: authMiddleware,
	}
}
