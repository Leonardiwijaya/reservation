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

// Index godoc
// @Summary List room types
// @Description Get a paginated list of room types.
// @Tags Room Types
// @Security BearerAuth
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} map[string]interface{} "Room types retrieved successfully"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 500 {object} map[string]string "Internal server error"
// @router /api/room-types/ [get]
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

// Show godoc
// @Summary Get room type
// @Description Get room type details by ID.
// @Tags Room Types
// @Security BearerAuth
// @Produce json
// @Param id path string true "Room type ID (UUID)"
// @Success 200 {object} map[string]interface{} "Room type retrieved successfully"
// @Failure 400 {object} map[string]string "Invalid room type ID"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 404 {object} map[string]string "Room type not found"
// @router /api/room-types/{id} [get]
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

// Store godoc
// @Summary Create room type
// @Description Create a new room type. Admin access required.
// @Tags Room Types
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body validation.StoreRoomTypeRequest true "Room type data"
// @Success 201 {object} map[string]string "Room type created"
// @Failure 400 {object} map[string]string "Invalid request"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 403 {object} map[string]string "Forbidden"
// @Failure 409 {object} map[string]string "Room type already exists"
// @Failure 500 {object} map[string]string "Internal server error"
// @router /api/room-types/ [post]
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

// Update godoc
// @Summary Update room type
// @Description Update an existing room type. Admin access required.
// @Tags Room Types
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Room type ID (UUID)"
// @Param request body validation.UpdateRoomTypeRequest true "Updated room type data"
// @Success 200 {object} map[string]string "Room type updated"
// @Failure 400 {object} map[string]string "Invalid request"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 403 {object} map[string]string "Forbidden"
// @Failure 404 {object} map[string]string "Room type not found"
// @Failure 500 {object} map[string]string "Internal server error"
// @router /api/room-types/{id} [put]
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

// Delete godoc
// @Summary Delete room type
// @Description Delete an existing room type. Admin access required.
// @Tags Room Types
// @Security BearerAuth
// @Produce json
// @Param id path string true "Room type ID (UUID)"
// @Success 200 {object} map[string]string "Room type deleted"
// @Failure 400 {object} map[string]string "Invalid room type ID"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 403 {object} map[string]string "Forbidden"
// @Failure 404 {object} map[string]string "Room type not found"
// @Failure 409 {object} map[string]string "Room type cannot be deleted"
// @Failure 500 {object} map[string]string "Internal server error"
// @router /api/room-types/{id} [delete]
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
