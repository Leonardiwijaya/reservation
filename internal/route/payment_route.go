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

func SetupPaymentRoutes(router *gin.RouterGroup, db *gorm.DB, jwtSecret string) {
	paymentRepository := repository.NewPaymentRepository(db)
	paymentService := service.NewPaymentService(paymentRepository)
	paymentHandler := handler.NewPaymentHandler(paymentService)

	payments := router.Group("/payments")
	payments.Use(middleware.AuthJWT(jwtSecret))
	payments.GET("", middleware.ValidateQuery[validation.PaymentListQuery](), paymentHandler.Index)
	payments.GET("/:id", middleware.ValidateURI[validation.PaymentIDParam](), paymentHandler.Show)
	payments.POST("/:id/pay", middleware.ValidateURI[validation.PaymentIDParam](), paymentHandler.Pay)

	admin := router.Group("/admin")
	admin.Use(middleware.AuthJWT(jwtSecret), middleware.RequireRole(model.UserRoleAdmin))
	admin.GET("/payments", middleware.ValidateQuery[validation.PaymentListQuery](), paymentHandler.AdminIndex)
	admin.GET("/payments/:id", middleware.ValidateURI[validation.PaymentIDParam](), paymentHandler.AdminShow)
	admin.POST("/payments/:id/refund", middleware.ValidateURI[validation.PaymentIDParam](), paymentHandler.Refund)
	admin.GET("/payments/summary", middleware.ValidateQuery[validation.PaymentSummaryQuery](), paymentHandler.AdminSummary)
	admin.GET("/payments/reconciliation", paymentHandler.AdminReconciliation)
}
