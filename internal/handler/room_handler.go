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

type RoomHandler struct {
	roomService *service.RoomService
}

func NewRoomHandler(roomService *service.RoomService) *RoomHandler {
	return &RoomHandler{
		roomService: roomService,
	}
}

// Index godoc
// @Summary List rooms
// @Description Get a paginated list of rooms with optional filters.
// @Tags Rooms
// @Security BearerAuth
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Param room_type_id query string false "Filter by room type UUID"
// @Param min_price query number false "Minimum price per night"
// @Param max_price query number false "Maximum price per night"
// @Param search query string false "Search room number or name"
// @Param status query string false "Room status" Enums(available, maintenance, inactive)
// @Param check_in query string false "Check-in date (YYYY-MM-DD)"
// @Param check_out query string false "Check-out date (YYYY-MM-DD)"
// @Success 200 {object} map[string]interface{} "Rooms retrieved successfully"
// @Failure 400 {object} map[string]string "Invalid query parameters"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 500 {object} map[string]string "Internal server error"
// @router /api/rooms/ [get]
func (h *RoomHandler) Index(c *gin.Context) {
	req, ok := getValidatedRequest[validation.RoomListQuery](c)
	if !ok {
		return
	}

	params := pagination.NewParams(req.Page, req.Limit)

	filter := repository.RoomFilter{
		Page:       params.Page,
		Limit:      params.Limit,
		Offset:     params.Offset,
		RoomTypeID: req.RoomTypeID,
		MinPrice:   req.MinPrice,
		MaxPrice:   req.MaxPrice,
		Search:     req.Search,
		Status:     req.Status,
		CheckIn:    req.CheckIn,
		CheckOut:   req.CheckOut,
	}

	rooms, metadata, err := h.roomService.ListRooms(
		c.Request.Context(),
		filter,
	)
	if err != nil {
		handleServiceError(c, err, "failed to retrieve rooms", "")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":       rooms,
		"pagination": metadata,
	})
}

// Show godoc
// @Summary Get room
// @Description Get room details by ID.
// @Tags Rooms
// @Security BearerAuth
// @Produce json
// @Param id path string true "Room ID (UUID)"
// @Success 200 {object} map[string]interface{} "Room retrieved successfully"
// @Failure 400 {object} map[string]string "Invalid room ID"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 404 {object} map[string]string "Room not found"
// @Failure 500 {object} map[string]string "Internal server error"
// @router /api/rooms/{id} [get]
func (h *RoomHandler) Show(c *gin.Context) {
	req, ok := getValidatedRequest[validation.RoomIDParam](c)
	if !ok {
		return
	}

	room, err := h.roomService.FindByID(
		c.Request.Context(),
		req.ID,
	)
	if err != nil {
		handleServiceError(
			c,
			err,
			"failed to retrieve room",
			"room not found",
		)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": room,
	})
}

// Store godoc
// @Summary Create room
// @Description Create a new room. Admin access required.
// @Tags Rooms
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body validation.StoreRoomRequest true "Room data"
// @Success 201 {object} map[string]string "Room created"
// @Failure 400 {object} map[string]string "Invalid request"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 403 {object} map[string]string "Forbidden"
// @Failure 409 {object} map[string]string "Room already exists or room type conflict"
// @Failure 500 {object} map[string]string "Internal server error"
// @router /api/rooms/ [post]
func (h *RoomHandler) Store(c *gin.Context) {
	req, ok := getValidatedRequest[validation.StoreRoomRequest](c)
	if !ok {
		return
	}

	room := &model.Room{
		RoomTypeID:    req.RoomTypeID,
		RoomNumber:    req.RoomNumber,
		Name:          req.Name,
		Description:   req.Description,
		PricePerNight: req.PricePerNight,
		Status:        req.Status,
	}

	if err := h.roomService.CreateRoom(
		c.Request.Context(),
		room,
	); err != nil {
		handleServiceError(
			c,
			err,
			"failed to create room",
			"",
		)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "room created",
	})
}

// Update godoc
// @Summary Update room
// @Description Update an existing room. Admin access required.
// @Tags Rooms
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Room ID (UUID)"
// @Param request body validation.UpdateRoomRequest true "Updated room data"
// @Success 200 {object} map[string]string "Room updated"
// @Failure 400 {object} map[string]string "Invalid request"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 403 {object} map[string]string "Forbidden"
// @Failure 404 {object} map[string]string "Room not found"
// @Failure 409 {object} map[string]string "Room update conflict"
// @Failure 500 {object} map[string]string "Internal server error"
// @router /api/rooms/{id} [put]
func (h *RoomHandler) Update(c *gin.Context) {
	uriReq, ok := getValidatedRequest[validation.RoomIDParam](c)
	if !ok {
		return
	}

	bodyReq, ok := getValidatedRequest[validation.UpdateRoomRequest](c)
	if !ok {
		return
	}

	room := &model.Room{
		ID:            uriReq.ID,
		RoomTypeID:    bodyReq.RoomTypeID,
		RoomNumber:    bodyReq.RoomNumber,
		Name:          bodyReq.Name,
		Description:   bodyReq.Description,
		PricePerNight: bodyReq.PricePerNight,
		Status:        bodyReq.Status,
	}

	if err := h.roomService.UpdateRoom(
		c.Request.Context(),
		room,
	); err != nil {
		handleServiceError(
			c,
			err,
			"failed to update room",
			"room not found",
		)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "room updated",
	})
}

// Delete godoc
// @Summary Delete room
// @Description Delete an existing room. Admin access required.
// @Tags Rooms
// @Security BearerAuth
// @Produce json
// @Param id path string true "Room ID (UUID)"
// @Success 200 {object} map[string]string "Room deleted"
// @Failure 400 {object} map[string]string "Invalid room ID"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 403 {object} map[string]string "Forbidden"
// @Failure 404 {object} map[string]string "Room not found"
// @Failure 409 {object} map[string]string "Room cannot be deleted"
// @Failure 500 {object} map[string]string "Internal server error"
// @router /api/rooms/{id} [delete]
func (h *RoomHandler) Delete(c *gin.Context) {
	req, ok := getValidatedRequest[validation.RoomIDParam](c)
	if !ok {
		return
	}

	if err := h.roomService.DeleteRoom(
		c.Request.Context(),
		req.ID,
	); err != nil {
		handleServiceError(
			c,
			err,
			"failed to delete room",
			"room not found",
		)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "room deleted",
	})
}

// CheckAvailability godoc
// @Summary Check room availability
// @Description Check whether a room is available for the requested date range.
// @Tags Rooms
// @Security BearerAuth
// @Produce json
// @Param id path string true "Room ID (UUID)"
// @Param check_in query string true "Check-in date (YYYY-MM-DD)"
// @Param check_out query string true "Check-out date (YYYY-MM-DD)"
// @Success 200 {object} map[string]interface{} "Room availability checked"
// @Failure 400 {object} map[string]string "Invalid request"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 404 {object} map[string]string "Room not found"
// @Failure 500 {object} map[string]string "Internal server error"
// @router /api/rooms/{id}/availability [get]
func (h *RoomHandler) CheckAvailability(c *gin.Context) {
	req, ok := getValidatedRequest[validation.RoomIDParam](c)
	if !ok {
		return
	}

	queryReq, ok := getValidatedRequest[validation.RoomAvailabilityQuery](c)
	if !ok {
		return
	}

	available, err := h.roomService.CheckAvailability(c.Request.Context(), req.ID, queryReq.CheckIn, queryReq.CheckOut)

	if err != nil {
		handleServiceError(
			c,
			err,
			"failed to check room availability",
			"room not found",
		)
		return
	}

	data := map[string]any{
		"room_id":   req.ID,
		"available": available,
		"check_in":  queryReq.CheckIn,
		"check_out": queryReq.CheckOut,
	}

	c.JSON(http.StatusOK, gin.H{
		"data":    data,
		"message": "room availability checked",
	})
}
