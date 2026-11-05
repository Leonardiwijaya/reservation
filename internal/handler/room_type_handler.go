package handler

import (
	"net/http"
	"reservation/internal/model"
	"reservation/internal/pagination"
	"reservation/internal/repository"
	"reservation/internal/service"
	"reservation/internal/validation"

	"github.com/gin-gonic/gin"
)

type RoomTypeHandler struct {
	roomTypeService *service.RoomTypeService
}

func NewRoomTypeHandler(roomTypeService *service.RoomTypeService) *RoomTypeHandler {
	return &RoomTypeHandler{
		roomTypeService: roomTypeService,
	}
}

func (h *RoomTypeHandler) Index(c *gin.Context) {
	req, ok := getValidatedRequest[validation.RoomTypeListQuery](c)
	if !ok {
		return
	}

	params := pagination.NewParams(req.Page, req.Limit)

	filter := repository.RoomTypeFilter{
		Page:   params.Page,
		Limit:  params.Limit,
		Offset: params.Offset,
	}

	roomTypes, metadata, err := h.roomTypeService.ListRoomTypes(
		c.Request.Context(),
		filter,
	)
	if err != nil {
		handleServiceError(
			c,
			err,
			"failed to retrieve room types",
			"",
		)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":       roomTypes,
		"pagination": metadata,
	})
}

func (h *RoomTypeHandler) Show(c *gin.Context) {
	req, ok := getValidatedRequest[validation.RoomTypeIDParam](c)
	if !ok {
		return
	}

	roomType, err := h.roomTypeService.FindByID(
		c.Request.Context(),
		req.ID,
	)
	if err != nil {
		handleServiceError(
			c,
			err,
			"failed to retrieve room type",
			"room type not found",
		)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": roomType,
	})
}

func (h *RoomTypeHandler) Store(c *gin.Context) {
	req, ok := getValidatedRequest[validation.StoreRoomTypeRequest](c)
	if !ok {
		return
	}

	roomType := &model.RoomType{
		Name:        req.Name,
		Description: req.Description,
	}

	if err := h.roomTypeService.CreateRoomType(
		c.Request.Context(),
		roomType,
	); err != nil {
		handleServiceError(
			c,
			err,
			"failed to create room type",
			"",
		)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "room type created",
	})
}

func (h *RoomTypeHandler) Update(c *gin.Context) {
	uriReq, ok := getValidatedRequest[validation.RoomTypeIDParam](c)
	if !ok {
		return
	}

	bodyReq, ok := getValidatedRequest[validation.UpdateRoomTypeRequest](c)
	if !ok {
		return
	}

	roomType := &model.RoomType{
		ID:          uriReq.ID,
		Name:        bodyReq.Name,
		Description: bodyReq.Description,
	}

	if err := h.roomTypeService.UpdateRoomType(
		c.Request.Context(),
		roomType,
	); err != nil {
		handleServiceError(
			c,
			err,
			"failed to update room type",
			"room type not found",
		)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "room type updated",
	})
}

func (h *RoomTypeHandler) Delete(c *gin.Context) {
	req, ok := getValidatedRequest[validation.RoomTypeIDParam](c)
	if !ok {
		return
	}

	if err := h.roomTypeService.DeleteRoomType(
		c.Request.Context(),
		req.ID,
	); err != nil {
		handleServiceError(
			c,
			err,
			"failed to delete room type",
			"room type not found",
		)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "room type deleted",
	})
}
