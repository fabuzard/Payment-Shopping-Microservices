package routes

import (
	"os"
	"payment-service/handler"
	"payment-service/middleware"

	"github.com/labstack/echo/v4"
)

func RegisterRoutes(e *echo.Echo, paymentHandler *handler.PaymentHandler) {
	e.POST("/payments", paymentHandler.Create, middleware.JWTMiddleware((os.Getenv("JWT_SECRET"))))
}
