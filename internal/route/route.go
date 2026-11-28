package route

import (
	"reservation/internal/config"
	"reservation/internal/handler"
	"reservation/internal/middleware"

	"gorm.io/gorm"

	"github.com/gin-gonic/gin"
)

func SetupRouter(db *gorm.DB, cfg config.Config) (*gin.Engine, error) {
	gin.SetMode(cfg.GinMode)

	router := gin.Default()

	if err := router.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		return nil, err
	}

	router.Use(middleware.RequestID())
	api := router.Group("/api")

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	healthHandler := handler.NewHealthHandler(sqlDB)

	router.GET("/health/live", healthHandler.Live)
	router.GET("/health/ready", healthHandler.Ready)

	SetupAuthRoutes(api, db, cfg.JWTSecret)
	SetupBookingRoutes(api, db, cfg.JWTSecret)
	SetupPaymentRoutes(api, db, cfg.JWTSecret)
	SetupRoomTypeRoutes(api, db, cfg.JWTSecret)
	SetupRoomRoutes(api, db, cfg.JWTSecret)

	return router, nil
}
