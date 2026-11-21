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
