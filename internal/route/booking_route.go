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

func SetupBookingRoutes(router *gin.RouterGroup, db *gorm.DB, jwtSecret string) {
	bookingRepository := repository.NewBookingRepository(db)
	bookingService := service.NewBookingService(bookingRepository)
	bookingHandler := handler.NewBookingHandler(bookingService)

	booking := router.Group("/bookings")
	booking.Use(middleware.AuthJWT(jwtSecret))
	booking.GET("", middleware.ValidateQuery[validation.BookingListQuery](), bookingHandler.GetBookings)
	booking.GET("/:id", middleware.ValidateQuery[validation.BookingIDParam](), bookingHandler.GetBookingByID)
	booking.POST("", middleware.ValidateJSON[validation.StoreBookingRequest](), bookingHandler.CreateBooking)
	booking.PUT("/:id", middleware.ValidateURI[validation.BookingIDParam](), middleware.ValidateJSON[validation.UpdateBookingRequest](), bookingHandler.UpdateBooking)
	booking.DELETE("/:id", middleware.ValidateURI[validation.BookingIDParam](), bookingHandler.DeleteBooking)
	booking.PATCH("/:id/status", middleware.ValidateURI[validation.BookingIDParam](), middleware.ValidateJSON[validation.UpdateBookingStatusRequest](), bookingHandler.UpdateBookingStatus)

}
