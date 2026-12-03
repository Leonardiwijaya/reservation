package handler

import (
	"net/http"
	"reservation/internal/middleware"
	"reservation/internal/repository"
	"reservation/internal/service"
	"reservation/internal/validation"

	"github.com/gin-gonic/gin"
)

type PaymentHandler struct {
	paymentService *service.PaymentService
}

func NewPaymentHandler(paymentService *service.PaymentService) *PaymentHandler {
	return &PaymentHandler{
		paymentService: paymentService,
	}
}

// Index godoc
// @Summary Get user payments
// @Description Get a paginated list of payments belonging to the authenticated user.
// @Tags Payments
// @Produce json
// @Param page query int false "Page number" minimum(1)
// @Param limit query int false "Items per page" minimum(1) maximum(100)
// @Param status query string false "Payment status" Enums(pending, paid, failed, expired, refunded)
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Security BearerAuth
// @router /api/payments [get]
func (h *PaymentHandler) Index(c *gin.Context) {
	userID := middleware.GetUserID(c)

	query, ok := getValidatedRequest[validation.PaymentListQuery](c)
	if !ok {
		return
	}

	filter := repository.PaymentFilter{
		UserID: userID,
		Page:   query.Page,
		Limit:  query.Limit,
		Offset: (query.Page - 1) * query.Limit,
		Status: query.Status,
	}

	payments, metadata, err := h.paymentService.GetPayments(c.Request.Context(), filter)

	if err != nil {
		handleServiceError(c, err, "failed to get payments", "payments not found")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":       payments,
		"pagination": metadata,
	})
}

// Show godoc
// @Summary Get payment by ID
// @Description Get payment details belonging to the authenticated user.
// @Tags Payments
// @Produce json
// @Param id path string true "Payment ID" format(uuid)
// @Success 200 {object} model.Payment
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Security BearerAuth
// @router /api/payments/{id} [get]
func (h *PaymentHandler) Show(c *gin.Context) {
	userID := middleware.GetUserID(c)

	uriReq, ok := getValidatedRequest[validation.PaymentIDParam](c)
	if !ok {
		return
	}

	payment, err := h.paymentService.GetPaymentByID(
		c.Request.Context(),
		uriReq.ID,
		userID,
	)
	if err != nil {
		handleServiceError(c, err, "failed to get payment", "payment not found")
		return
	}

	c.JSON(http.StatusOK, payment)
}

// Pay godoc
// @Summary Pay for a booking
// @Description Process payment for the authenticated user's booking.
// @Tags Payments
// @Produce json
// @Param id path string true "Payment ID" format(uuid)
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 409 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Security BearerAuth
// @router /api/payments/{id}/pay [post]
func (h *PaymentHandler) Pay(c *gin.Context) {
	userID := middleware.GetUserID(c)

	uriReq, ok := getValidatedRequest[validation.PaymentIDParam](c)
	if !ok {
		return
	}

	if err := h.paymentService.Pay(c.Request.Context(), uriReq.ID, userID); err != nil {
		handleServiceError(c, err, "failed to process payment", "payment not found")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "payment successful",
	})
}

// AdminIndex godoc
// @Summary Get all payments
// @Description Get a paginated list of all payments. Admin only.
// @Tags Admin Payments
// @Produce json
// @Param page query int false "Page number" minimum(1)
// @Param limit query int false "Items per page" minimum(1) maximum(100)
// @Param status query string false "Payment status" Enums(pending, paid, failed, expired, refunded)
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Security BearerAuth
// @router /api/admin/payments [get]
func (h *PaymentHandler) AdminIndex(c *gin.Context) {
	query, ok := getValidatedRequest[validation.PaymentListQuery](c)
	if !ok {
		return
	}

	filter := repository.PaymentFilter{
		Page:   query.Page,
		Limit:  query.Limit,
		Offset: (query.Page - 1) * query.Limit,
		Status: query.Status,
	}

	payments, metadata, err := h.paymentService.GetAllPayments(c.Request.Context(), filter)
	if err != nil {
		handleServiceError(c, err, "failed to get payments", "payments not found")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":       payments,
		"pagination": metadata,
	})
}

// AdminShow godoc
// @Summary Get payment details
// @Description Get payment details by ID. Admin only.
// @Tags Admin Payments
// @Produce json
// @Param id path string true "Payment ID" format(uuid)
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Security BearerAuth
// @router /api/admin/payments/{id} [get]
func (h *PaymentHandler) AdminShow(c *gin.Context) {
	uriReq, ok := getValidatedRequest[validation.PaymentIDParam](c)
	if !ok {
		return
	}

	payment, err := h.paymentService.AdminGetPaymentByID(
		c.Request.Context(),
		uriReq.ID,
	)
	if err != nil {
		handleServiceError(c, err, "failed to get payment", "payment not found")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": payment,
	})
}

// Refund godoc
// @Summary Refund payment
// @Description Refund a payment. Admin only.
// @Tags Admin Payments
// @Produce json
// @Param id path string true "Payment ID" format(uuid)
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 409 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Security BearerAuth
// @router /api/admin/payments/{id}/refund [post]
func (h *PaymentHandler) Refund(c *gin.Context) {
	uriReq, ok := getValidatedRequest[validation.PaymentIDParam](c)
	if !ok {
		return
	}

	adminID := middleware.GetUserID(c)

	if err := h.paymentService.Refund(
		c.Request.Context(),
		uriReq.ID,
		adminID,
	); err != nil {
		handleServiceError(c, err, "failed to refund", "payment not found")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "payment refunded successfully",
	})
}

// AdminSummary godoc
// @Summary Get payment summary
// @Description Get payment summary within an optional date range. Admin only.
// @Tags Admin Payments
// @Produce json
// @Param start_date query string false "Start date (YYYY-MM-DD)"
// @Param end_date query string false "End date (YYYY-MM-DD)"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Security BearerAuth
// @router /api/admin/payments/summary [get]
func (h *PaymentHandler) AdminSummary(c *gin.Context) {
	query, ok := getValidatedRequest[validation.PaymentSummaryQuery](c)
	if !ok {
		return
	}

	summary, err := h.paymentService.GetSummary(
		c.Request.Context(),
		query.StartDate,
		query.EndDate,
	)
	if err != nil {
		handleServiceError(c, err, "failed to get payment summary", "")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": summary,
	})
}

// AdminReconciliation godoc
// @Summary Get payment reconciliation
// @Description Get payment reconciliation data. Admin only.
// @Tags Admin Payments
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Security BearerAuth
// @router /api/admin/payments/reconciliation [get]
func (h *PaymentHandler) AdminReconciliation(c *gin.Context) {
	reconciliations, err := h.paymentService.GetReconciliation(
		c.Request.Context(),
	)
	if err != nil {
		handleServiceError(c, err, "failed to get payment reconciliation", "")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": reconciliations,
	})
}
