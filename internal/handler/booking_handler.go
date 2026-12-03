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

// GetBookings godoc
// @Summary List user's bookings
// @Description Get a paginated list of bookings belonging to the authenticated user.
// @Tags Bookings
// @Security BearerAuth
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Param status query string false "Booking status" Enums(pending, confirmed, cancelled)
// @Success 200 {object} map[string]interface{} "Bookings retrieved successfully"
// @Failure 400 {object} map[string]string "Invalid query parameters"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 500 {object} map[string]string "Internal server error"
// @router /api/bookings [get]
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

// GetAllBookings godoc
// @Summary List all bookings
// @Description Get a paginated list of all bookings. Admin access required.
// @Tags Admin Bookings
// @Security BearerAuth
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Param status query string false "Booking status" Enums(pending, confirmed, cancelled)
// @Success 200 {object} map[string]interface{} "Bookings retrieved successfully"
// @Failure 400 {object} map[string]string "Invalid query parameters"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 403 {object} map[string]string "Forbidden"
// @Failure 500 {object} map[string]string "Internal server error"
// @router /api/admin/bookings [get]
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

// GetBookingByID godoc
// @Summary Get user's booking
// @Description Get booking details by ID. Users can only access their own bookings.
// @Tags Bookings
// @Security BearerAuth
// @Produce json
// @Param id path string true "Booking ID (UUID)"
// @Success 200 {object} map[string]interface{} "Booking retrieved successfully"
// @Failure 400 {object} map[string]string "Invalid booking ID"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 404 {object} map[string]string "Booking not found"
// @Failure 500 {object} map[string]string "Internal server error"
// @router /api/bookings/{id} [get]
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

// GetBookingByAdmin godoc
// @Summary Get booking by admin
// @Description Get booking details by ID. Admin access required.
// @Tags Admin Bookings
// @Security BearerAuth
// @Produce json
// @Param id path string true "Booking ID (UUID)"
// @Success 200 {object} model.Booking "Booking retrieved successfully"
// @Failure 400 {object} map[string]string "Invalid booking ID"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 403 {object} map[string]string "Forbidden"
// @Failure 404 {object} map[string]string "Booking not found"
// @Failure 500 {object} map[string]string "Internal server error"
// @router /api/admin/bookings/{id} [get]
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

// CreateBooking godoc
// @Summary Create booking
// @Description Create a booking and its associated payment.
// @Tags Bookings
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body validation.StoreBookingRequest true "Booking data"
// @Success 201 {object} map[string]string "Booking created"
// @Failure 400 {object} map[string]string "Invalid booking data"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 404 {object} map[string]string "Room not found"
// @Failure 409 {object} map[string]string "Room unavailable or booking conflict"
// @Failure 500 {object} map[string]string "Internal server error"
// @router /api/bookings [post]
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

// UpdateBooking godoc
// @Summary Update booking
// @Description Update an existing booking belonging to the authenticated user.
// @Tags Bookings
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Booking ID (UUID)"
// @Param request body validation.UpdateBookingRequest true "Updated booking data"
// @Success 200 {object} map[string]string "Booking updated"
// @Failure 400 {object} map[string]string "Invalid booking data"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 404 {object} map[string]string "Booking not found"
// @Failure 409 {object} map[string]string "Booking cannot be updated or room unavailable"
// @Failure 500 {object} map[string]string "Internal server error"
// @router /api/bookings/{id} [put]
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

// DeleteBooking godoc
// @Summary Delete booking
// @Description Delete a booking belonging to the authenticated user.
// @Tags Bookings
// @Security BearerAuth
// @Produce json
// @Param id path string true "Booking ID (UUID)"
// @Success 200 {object} map[string]string "Booking deleted"
// @Failure 400 {object} map[string]string "Invalid booking ID"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 404 {object} map[string]string "Booking not found"
// @Failure 409 {object} map[string]string "Booking cannot be deleted"
// @Failure 500 {object} map[string]string "Internal server error"
// @router /api/bookings/{id} [delete]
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

// CancelBooking godoc
// @Summary Cancel booking
// @Description Cancel a booking belonging to the authenticated user.
// @Tags Bookings
// @Security BearerAuth
// @Produce json
// @Param id path string true "Booking ID (UUID)"
// @Success 200 {object} map[string]string "Booking cancelled"
// @Failure 400 {object} map[string]string "Invalid booking ID"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 404 {object} map[string]string "Booking not found"
// @Failure 409 {object} map[string]string "Booking cannot be cancelled"
// @Failure 500 {object} map[string]string "Internal server error"
// @router /api/bookings/{id}/cancel [patch]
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

// CancelBookingByAdmin godoc
// @Summary Cancel booking by admin
// @Description Cancel a booking. Admin access required.
// @Tags Admin Bookings
// @Security BearerAuth
// @Produce json
// @Param id path string true "Booking ID (UUID)"
// @Success 200 {object} map[string]string "Booking cancelled"
// @Failure 400 {object} map[string]string "Invalid booking ID"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 403 {object} map[string]string "Forbidden"
// @Failure 404 {object} map[string]string "Booking not found"
// @Failure 409 {object} map[string]string "Booking cannot be cancelled"
// @Failure 500 {object} map[string]string "Internal server error"
// @router /api/admin/bookings/{id}/cancel [patch]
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
