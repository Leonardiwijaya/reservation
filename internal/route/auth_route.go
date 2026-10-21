package route

import (
	"reservation/internal/handler"
	"reservation/internal/repository"
	"reservation/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupAuthRoutes(router *gin.RouterGroup, db *gorm.DB, jwtSecret string) {

	userRepository := repository.NewUserRepository(db)

	jwtService := service.NewJWTService(jwtSecret)

	authService := service.NewAuthService(userRepository, jwtService)

	authHandler := handler.NewAuthHandler(authService)

	auth := router.Group("/auth")
	auth.POST("/register", authHandler.Register)
	auth.POST("login", authHandler.Login)
}
