package routes

import (
	"payment-service/handler"

	"github.com/labstack/echo/v4"
)

func RegisterRoutes(e *echo.Echo, paymentHandler *handler.PaymentHandler) {
	e.POST("/payments", paymentHandler.Create)
}
