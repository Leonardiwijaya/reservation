package route

import (
	"reservation/internal/handler"
	"reservation/internal/middleware"
	"reservation/internal/repository"
	"reservation/internal/service"
	"reservation/internal/validation"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

func SetupAuthRoutes(router *gin.RouterGroup, db *gorm.DB, redisClient *redis.Client, jwtSecret string) {

	refreshTokenRepository := repository.NewRefreshTokenRepository(db)
	userRepository := repository.NewUserRepository(db)

	jwtService := service.NewJWTService(jwtSecret)

	authService := service.NewAuthService(userRepository, refreshTokenRepository, jwtService)

	authHandler := handler.NewAuthHandler(authService)

	auth := router.Group("/auth")
	auth.POST("/register", middleware.RateLimit(redisClient, "register", 5, time.Hour), middleware.ValidateJSON[validation.RegisterRequest](), authHandler.Register)
	auth.POST("login", middleware.RateLimit(redisClient, "login", 5, time.Minute),
		middleware.RateLimitByEmail(redisClient, "login_email", 10, 15*time.Minute, jwtSecret),
		middleware.ValidateJSON[validation.LoginRequest](), authHandler.Login)
	auth.POST("/refresh", middleware.ValidateJSON[validation.RefreshTokenRequest](), authHandler.Refresh)
	auth.POST("/logout", middleware.ValidateJSON[validation.LogoutRequest](), authHandler.Logout)
}
