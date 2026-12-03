package route

import (
	"reservation/internal/config"
	"reservation/internal/handler"
	"reservation/internal/middleware"
	"time"

	"gorm.io/gorm"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func SetupRouter(db *gorm.DB, redisClient *redis.Client, cfg config.Config) (*gin.Engine, error) {
	gin.SetMode(cfg.GinMode)

	router := gin.New()

	router.Use(gin.Recovery())

	router.Use(cors.New(cors.Config{
		AllowOrigins: cfg.AllowedOrigins,
		AllowMethods: []string{
			"GET",
			"POST",
			"PUT",
			"PATCH",
			"DELETE",
			"OPTIONS",
		},
		AllowHeaders: []string{
			"Origin",
			"Content-Type",
			"Authorization",
			"X-Request-ID",
		},
		ExposeHeaders: []string{
			"X-Request-ID",
		},
		AllowCredentials: false,
		MaxAge:           12 * time.Hour,
	}))

	if err := router.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		return nil, err
	}

	router.Use(middleware.SecurityHeaders())
	router.Use(middleware.RequestID())
	router.Use(middleware.RequestLogger())
	api := router.Group("/api")
	api.Use(
		middleware.RateLimit(
			redisClient,
			"api",
			100,
			time.Minute,
		),
	)

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	healthHandler := handler.NewHealthHandler(sqlDB)

	router.GET("/health/live", healthHandler.Live)
	router.GET("/health/ready", healthHandler.Ready)
	router.GET(
		"/swagger/*any",
		ginSwagger.WrapHandler(swaggerFiles.Handler),
	)

	SetupAuthRoutes(api, db, redisClient, cfg.JWTSecret)
	SetupBookingRoutes(api, db, redisClient, cfg.JWTSecret)
	SetupPaymentRoutes(api, db, cfg.JWTSecret)
	SetupRoomTypeRoutes(api, db, cfg.JWTSecret)
	SetupRoomRoutes(api, db, cfg.JWTSecret)

	return router, nil
}
