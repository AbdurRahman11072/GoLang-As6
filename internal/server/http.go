package server

import (
	"spotsync/internal/auth"
	"spotsync/internal/config"
	"spotsync/internal/handler"
	"spotsync/internal/middlewares"
	"spotsync/internal/models"
	"spotsync/internal/repository"
	"spotsync/internal/service"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"gorm.io/gorm"
)

type CustomValidator struct {
	validator *validator.Validate
}

func (cv *CustomValidator) Validate(i interface{}) error {
	return cv.validator.Struct(i)
}

func Start(db *gorm.DB, cfg *config.Config) {
	// AutoMigrate all models
	db.AutoMigrate(&models.User{}, &models.ParkingZone{}, &models.Reservation{})

	e := echo.New()
	e.Validator = &CustomValidator{validator: validator.New()}
	e.Use(middleware.RequestLogger())

	e.GET("/health", func(c *echo.Context) error {
		return c.JSON(200, map[string]interface{}{"success": true, "message": "Server is healthy"})
	})

	// Dependency Injection Setup
	jwtService := auth.NewJWTService(cfg.JwtSecret)

	userRepo := repository.NewUserRepository(db)
	authService := service.NewAuthService(userRepo, jwtService)
	authHandler := handler.NewAuthHandler(authService)

	zoneRepo := repository.NewZoneRepository(db)
	zoneService := service.NewZoneService(zoneRepo)
	zoneHandler := handler.NewZoneHandler(zoneService)

	resRepo := repository.NewReservationRepository(db)
	resService := service.NewReservationService(resRepo)
	resHandler := handler.NewReservationHandler(resService)

	// Middlewares
	authMiddleware := middlewares.AuthMiddleware(jwtService)
	adminMiddleware := middlewares.AdminMiddleware()

	// Routes Setup
	api := e.Group("/api/v1")

	// Auth Routes
	api.POST("/auth/register", authHandler.Register)
	api.POST("/auth/login", authHandler.Login)

	// Zone Routes
	api.GET("/zones", zoneHandler.GetAllZones)
	api.GET("/zones/:id", zoneHandler.GetZoneByID)
	api.POST("/zones", zoneHandler.CreateZone, authMiddleware, adminMiddleware)
	api.PATCH("/zones/:id", zoneHandler.UpdateZone, authMiddleware, adminMiddleware)
	api.DELETE("/zones/:id", zoneHandler.DeleteZone, authMiddleware, adminMiddleware)

	// Reservation Routes
	api.POST("/reservations", resHandler.Reserve, authMiddleware)
	api.GET("/reservations/my-reservations", resHandler.GetMyReservations, authMiddleware)
	api.DELETE("/reservations/:id", resHandler.CancelReservation, authMiddleware)
	api.GET("/reservations", resHandler.GetAllReservations, authMiddleware, adminMiddleware)

	// Start Server
	e.Start(":" + cfg.Port)
}
