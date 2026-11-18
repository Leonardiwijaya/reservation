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
