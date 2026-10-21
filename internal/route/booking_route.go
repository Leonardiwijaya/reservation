package route

import (
	"reservation/internal/handler"
	"reservation/internal/middleware"
	"reservation/internal/repository"
	"reservation/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupBookingRoutes(router *gin.RouterGroup, db *gorm.DB, jwtSecret string) {
	bookingRepository := repository.NewBookingRepository(db)
	bookingService := service.NewBookingService(bookingRepository)
	bookingHandler := handler.NewBookingHandler(bookingService)

	booking := router.Group("/bookings")
	booking.Use(middleware.AuthJWT(jwtSecret))
	booking.POST("", bookingHandler.CreateBooking)
	booking.GET("", bookingHandler.GetBookings)
	booking.GET("/:id", bookingHandler.GetBookingByID)
	booking.PUT("/:id", bookingHandler.UpdateBooking)
	booking.DELETE("/:id", bookingHandler.DeleteBooking)
}
