package handler

import (
	"net/http"
	"reservation/internal/middleware"
	"reservation/internal/model"
	"reservation/internal/pagination"
	"reservation/internal/repository"
	"reservation/internal/service"
	"reservation/internal/validation"

	"github.com/gin-gonic/gin"
)

type BookingHandler struct {
	bookingService *service.BookingService
}

func NewBookingHandler(bookingService *service.BookingService) *BookingHandler {
	return &BookingHandler{
		bookingService: bookingService,
	}
}

func (h *BookingHandler) GetBookings(c *gin.Context) {
	userID := middleware.GetUserID(c)
	req, ok := getValidatedRequest[validation.BookingListQuery](c)
	if !ok {
		return
	}

	params := pagination.NewParams(req.Page, req.Limit)

	filter := repository.BookingFilter{
		UserID: userID,
		Page:   params.Page,
		Limit:  params.Limit,
		Offset: params.Offset,
		Status: req.Status,
	}

	bookings, metadata, err := h.bookingService.ListBookings(
		c.Request.Context(),
		filter,
	)

	if err != nil {
		handleServiceError(c, err, "failed to retrieve bookings", "")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":       bookings,
		"pagination": metadata,
	})
}

func (h *BookingHandler) GetAllBookings(c *gin.Context) {
	req, ok := getValidatedRequest[validation.BookingListQuery](c)
	if !ok {
		return
	}

	params := pagination.NewParams(req.Page, req.Limit)

	filter := repository.BookingFilter{
		Page:   params.Page,
		Limit:  params.Limit,
		Offset: params.Offset,
		Status: req.Status,
	}

	bookings, metadata, err := h.bookingService.ListBookings(
		c.Request.Context(),
		filter,
	)

	if err != nil {
		handleServiceError(c, err, "failed to retrieve bookings", "")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":       bookings,
		"pagination": metadata,
	})
}

func (h *BookingHandler) GetBookingByID(c *gin.Context) {
	req, ok := getValidatedRequest[validation.BookingIDParam](c)
	if !ok {
		return
	}

	booking, err := h.bookingService.FindByID(
		c.Request.Context(),
		req.ID,
		middleware.GetUserID(c),
	)

	if err != nil {
		handleServiceError(c, err, "failed to retrieve bookings", "booking not found")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": booking,
	})
}

func (h *BookingHandler) GetBookingByAdmin(c *gin.Context) {
	uriReq, ok := getValidatedRequest[validation.BookingIDParam](c)
	if !ok {
		return
	}

	booking, err := h.bookingService.FindByID(
		c.Request.Context(),
		uriReq.ID,
		"",
	)
	if err != nil {
		handleServiceError(c, err, "failed to get booking", "booking not found")
		return
	}

	c.JSON(http.StatusOK, booking)
}

func (h *BookingHandler) CreateBooking(c *gin.Context) {
	userID := middleware.GetUserID(c)
	req, ok := getValidatedRequest[validation.StoreBookingRequest](c)

	if !ok {
		return
	}

	booking := &model.Booking{
		UserID:   userID,
		RoomID:   req.RoomID,
		CheckIn:  req.CheckIn,
		CheckOut: req.CheckOut,
	}

	if err := h.bookingService.CreateBooking(c.Request.Context(), booking, req.PaymentMethod); err != nil {
		handleServiceError(c, err, "failed to create booking", "")
		return
	}

	c.JSON(201, gin.H{
		"message": "booking created",
	})
}

func (h *BookingHandler) UpdateBooking(c *gin.Context) {
	userID := middleware.GetUserID(c)
	uriReq, ok := getValidatedRequest[validation.BookingIDParam](c)
	if !ok {
		return
	}

	req, ok := getValidatedRequest[validation.UpdateBookingRequest](c)
	if !ok {
		return
	}

	booking := &model.Booking{
		ID:       uriReq.ID,
		RoomID:   req.RoomID,
		CheckIn:  req.CheckIn,
		CheckOut: req.CheckOut,
	}

	if err := h.bookingService.UpdateBooking(c.Request.Context(), booking, userID); err != nil {
		handleServiceError(c, err, "failed to update booking", "booking not found")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "booking updated",
	})
}

func (h *BookingHandler) DeleteBooking(c *gin.Context) {
	userID := middleware.GetUserID(c)
	req, ok := getValidatedRequest[validation.BookingIDParam](c)
	if !ok {
		return
	}

	if err := h.bookingService.DeleteBooking(c.Request.Context(), req.ID, userID); err != nil {
		handleServiceError(c, err, "failed to delete booking", "booking not found")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "booking deleted",
	})
}

func (h *BookingHandler) CancelBooking(c *gin.Context) {
	userID := middleware.GetUserID(c)
	uriReq, ok := getValidatedRequest[validation.BookingIDParam](c)
	if !ok {
		return
	}

	if err := h.bookingService.CancelBooking(c.Request.Context(), uriReq.ID, userID); err != nil {
		handleServiceError(c, err, "failed to update booking status", "booking not found")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "booking cancelled",
	})
}

func (h *BookingHandler) CancelBookingByAdmin(c *gin.Context) {
	uriReq, ok := getValidatedRequest[validation.BookingIDParam](c)
	if !ok {
		return
	}

	if err := h.bookingService.CancelBookingByAdmin(
		c.Request.Context(),
		uriReq.ID,
	); err != nil {
		handleServiceError(c, err, "failed to cancel booking", "booking not found")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "booking cancelled",
	})
}
