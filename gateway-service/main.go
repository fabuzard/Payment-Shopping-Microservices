// @title Payment Service API
// @version 1.0
// @description Payment Service API for managing payments
// @host localhost:8081
// @BasePath /
// @schemes http
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
package main

import (
	"gateway-service/grpc"
	"gateway-service/handlers"
	"gateway-service/routes"
	"log"
	"os"

	_ "gateway-service/docs"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	echoSwagger "github.com/swaggo/echo-swagger"
)

func main() {

	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, relying on environment variables")
	}

	addr := os.Getenv("PAYMENT_SERVICE_ADDR")
	if addr == "" {
		log.Fatal("PAYMENT_SERVICE_ADDR is not set")
	}

	// Initialize gRPC client
	paymentClient, err := grpc.NewPaymentServiceClient(addr) // gRPC target address
	if err != nil {
		log.Fatalf("Failed to connect to payment service: %v", err)
	}

	// Create Echo instance
	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	e.GET("/swagger/*", echoSwagger.WrapHandler)

	// Wrap gRPC client in handler
	paymentHandler := handlers.NewPaymentHandler(paymentClient)

	// Setup routes with payment handler
	routes.SetupRoutes(e, paymentHandler)

	// Start the gateway server (REST)
	if err := e.Start(":8000"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
