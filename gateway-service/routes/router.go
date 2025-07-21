package routes

import (
	"gateway-service/handlers"

	"github.com/labstack/echo/v4"
)

func SetupRoutes(e *echo.Echo, paymentHandler *handlers.PaymentHandler) {
	e.POST("/login", handlers.LoginHandler)
	e.POST("/register", handlers.RegisterHandler)

	// Payment Routes rest to gRPC
	e.POST("/payments", paymentHandler.CreatePayment)
	e.GET("/payments", paymentHandler.GetPayments)
	e.GET("/payments/:id", paymentHandler.GetPaymentByID)
	e.DELETE("/payments/:id", paymentHandler.DeletePaymentByID)
}
