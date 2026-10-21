package handler

import (
	"database/sql"
	"errors"
	"net/http"
	"reservation/internal/middleware"
	"reservation/internal/model"
	"reservation/internal/pagination"
	"reservation/internal/repository"
	"reservation/internal/response"
	"reservation/internal/service"
	"reservation/internal/validation"
	"time"

	"github.com/gin-gonic/gin"
)

type BookingHandler struct {
	bookingService *service.BookingService
}

type CreateBookingRequest struct {
	RoomID   string `json:"room_id" binding:"required"`
	CheckIn  string `json:"check_in" binding:"required"`
	CheckOut string `json:"check_out" binding:"required"`
}

type UpdateBookingRequest struct {
	RoomID   string `json:"room_id" binding:"required"`
	CheckIn  string `json:"check_in" binding:"required"`
	CheckOut string `json:"check_out" binding:"required"`
	Status   string `json:"status" binding:"required"`
}

func NewBookingHandler(bookingService *service.BookingService) *BookingHandler {
	return &BookingHandler{
		bookingService: bookingService,
	}
}

func (h *BookingHandler) GetBookings(c *gin.Context) {
	query, err := validation.ParseBookingListQuery(c.Request.URL.Query())
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	userID := middleware.GetUserID(c)
	params := pagination.NewParams(query.Page, query.Limit)

	filter := repository.BookingFilter{
		UserID: userID,
		Page:   params.Page,
		Limit:  params.Limit,
		Offset: params.Offset,
		Status: query.Status,
	}

	bookings, metadata, err := h.bookingService.ListBookings(
		c.Request.Context(),
		filter,
	)
	if err != nil {
		middleware.FromContext(c).Error(
			"failed to retrieve bookings",
			"error", err,
		)

		response.Error(
			c,
			http.StatusInternalServerError,
			"failed to retrieve bookings",
		)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":       bookings,
		"pagination": metadata,
	})
}

func (h *BookingHandler) GetBookingByID(c *gin.Context) {
	id := c.Param("id")
	userID := middleware.GetUserID(c)

	if !validation.IsValidUUID(id) {
		response.Error(c, http.StatusBadRequest, "invalid booking id")
		return
	}

	booking, err := h.bookingService.FindByID(
		c.Request.Context(),
		id,
		userID,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			response.Error(
				c,
				http.StatusNotFound,
				"booking not found",
			)
			return
		}

		middleware.FromContext(c).Error(
			"failed to retrieve booking",
			"error", err,
		)
		response.Error(
			c,
			http.StatusInternalServerError,
			"failed to retrieve booking",
		)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": booking,
	})
}

func (h *BookingHandler) CreateBooking(c *gin.Context) {
	var req CreateBookingRequest
	userID := middleware.GetUserID(c)

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid request",
		})
		return
	}

	checkIn, err := time.Parse("http.StatusOK6-01-02", req.CheckIn)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid check_in",
		})
		return
	}

	checkOut, err := time.Parse("http.StatusOK6-01-02", req.CheckOut)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid check_out",
		})
		return
	}

	booking := &model.Booking{
		UserID:   userID,
		RoomID:   req.RoomID,
		CheckIn:  checkIn,
		CheckOut: checkOut,
	}

	if err := h.bookingService.CreateBooking(c.Request.Context(), booking); err != nil {
		if errors.Is(err, service.ErrInvalidInput) {
			response.Error(c, http.StatusBadRequest, err.Error())
			return
		}

		middleware.FromContext(c).Error(
			"failed to create booking",
			"error", err,
		)
		response.Error(
			c,
			http.StatusInternalServerError,
			"failed to create booking",
		)
		return
	}

	c.JSON(201, gin.H{
		"message": "booking created",
	})
}

func (h *BookingHandler) UpdateBooking(c *gin.Context) {
	id := c.Param("id")
	userID := middleware.GetUserID(c)

	if !validation.IsValidUUID(id) {
		response.Error(c, http.StatusBadRequest, "invalid booking id")
		return
	}

	var req UpdateBookingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid request",
		})
		return
	}

	checkIn, err := time.Parse("http.StatusOK6-01-02", req.CheckIn)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid check_in",
		})
		return
	}

	checkOut, err := time.Parse("http.StatusOK6-01-02", req.CheckOut)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid check_out",
		})
		return
	}

	booking := &model.Booking{
		ID:       id,
		RoomID:   req.RoomID,
		CheckIn:  checkIn,
		CheckOut: checkOut,
		Status:   req.Status,
	}

	if err := h.bookingService.UpdateBooking(c.Request.Context(), booking, userID); err != nil {

		if errors.Is(err, service.ErrInvalidInput) {
			response.Error(c, http.StatusBadRequest, err.Error())
			return
		}

		if errors.Is(err, sql.ErrNoRows) {
			response.Error(c, http.StatusNotFound, "booking not found")
			return
		}

		middleware.FromContext(c).Error(
			"failed to update booking",
			"error", err,
		)
		response.Error(
			c,
			http.StatusInternalServerError,
			"failed to update booking",
		)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "booking updated",
	})
}

func (h *BookingHandler) DeleteBooking(c *gin.Context) {
	id := c.Param("id")
	userID := middleware.GetUserID(c)

	if !validation.IsValidUUID(id) {
		response.Error(c, http.StatusBadRequest, "invalid booking id")
		return
	}

	if err := h.bookingService.DeleteBooking(c.Request.Context(), id, userID); err != nil {
		if errors.Is(err, service.ErrInvalidInput) {
			response.Error(c, http.StatusBadRequest, err.Error())
			return
		}

		if errors.Is(err, sql.ErrNoRows) {
			response.Error(c, http.StatusNotFound, "booking not found")
			return
		}

		middleware.FromContext(c).Error(
			"failed to delete booking",
			"error", err,
		)
		response.Error(
			c,
			http.StatusInternalServerError,
			"failed to delete booking",
		)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "booking deleted",
	})
}
