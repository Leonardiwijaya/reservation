package route

import (
	"reservation/internal/handler"
	"reservation/internal/middleware"
	"reservation/internal/repository"
	"reservation/internal/service"
	"reservation/internal/validation"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupAuthRoutes(router *gin.RouterGroup, db *gorm.DB, jwtSecret string) {

	userRepository := repository.NewUserRepository(db)

	jwtService := service.NewJWTService(jwtSecret)

	authService := service.NewAuthService(userRepository, jwtService)

	authHandler := handler.NewAuthHandler(authService)

	auth := router.Group("/auth")
	auth.POST("/register", middleware.ValidateJSON[validation.RegisterRequest](), authHandler.Register)
	auth.POST("login", middleware.ValidateJSON[validation.LoginRequest](), authHandler.Login)
}
