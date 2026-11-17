package route

import (
	"reservation/internal/handler"
	"reservation/internal/middleware"
	"reservation/internal/model"
	"reservation/internal/repository"
	"reservation/internal/service"
	"reservation/internal/validation"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRoomRoutes(router *gin.RouterGroup, db *gorm.DB, jwtSecret string) {
	roomRepository := repository.NewRoomRepository(db)
	roomService := service.NewRoomService(roomRepository)
	roomHandler := handler.NewRoomHandler(roomService)

	rooms := router.Group("/rooms")
	rooms.Use(middleware.AuthJWT(jwtSecret))
	rooms.GET(
		"/",
		middleware.ValidateQuery[validation.RoomListQuery](),
		roomHandler.Index,
	)

	rooms.GET(
		"/:id",
		middleware.ValidateURI[validation.RoomIDParam](),
		roomHandler.Show,
	)

	rooms.POST(
		"/",
		middleware.RequireRole(model.UserRoleAdmin),
		middleware.ValidateJSON[validation.StoreRoomRequest](),
		roomHandler.Store,
	)

	rooms.PUT(
		"/:id",
		middleware.RequireRole(model.UserRoleAdmin),
		middleware.ValidateURI[validation.RoomIDParam](),
		middleware.ValidateJSON[validation.UpdateRoomRequest](),
		roomHandler.Update,
	)

	rooms.DELETE(
		"/:id",
		middleware.RequireRole(model.UserRoleAdmin),
		middleware.ValidateURI[validation.RoomIDParam](),
		roomHandler.Delete,
	)

	rooms.GET("/:id/availability", middleware.ValidateURI[validation.RoomIDParam](), middleware.ValidateQuery[validation.RoomAvailabilityQuery](), roomHandler.CheckAvailability)
}
