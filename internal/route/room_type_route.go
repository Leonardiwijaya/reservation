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

func SetupRoomTypeRoutes(router *gin.RouterGroup, db *gorm.DB, jwtSecret string) {
	roomTypeRepository := repository.NewRoomTypeRepository(db)
	roomTypeService := service.NewRoomTypeService(roomTypeRepository)
	roomTypeHandler := handler.NewRoomTypeHandler(roomTypeService)

	roomTypes := router.Group("/room-types")
	roomTypes.Use(middleware.AuthJWT(jwtSecret))
	roomTypes.GET(
		"/",
		middleware.ValidateQuery[validation.RoomTypeListQuery](),
		roomTypeHandler.Index,
	)

	roomTypes.GET(
		"/:id",
		middleware.ValidateURI[validation.RoomTypeIDParam](),
		roomTypeHandler.Show,
	)

	roomTypes.POST(
		"/",
		middleware.RequireRole(model.UserRoleAdmin),
		middleware.ValidateJSON[validation.StoreRoomTypeRequest](),
		roomTypeHandler.Store,
	)

	roomTypes.PUT(
		"/:id",
		middleware.RequireRole(model.UserRoleAdmin),
		middleware.ValidateURI[validation.RoomTypeIDParam](),
		middleware.ValidateJSON[validation.UpdateRoomTypeRequest](),
		roomTypeHandler.Update,
	)

	roomTypes.DELETE(
		"/:id",
		middleware.RequireRole(model.UserRoleAdmin),
		middleware.ValidateURI[validation.RoomTypeIDParam](),
		roomTypeHandler.Delete,
	)
}
