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
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"payment-service/config"
	grpcDelivery "payment-service/delivery/grpc"
	"payment-service/handler"
	"payment-service/helpers"
	"payment-service/middleware"
	"payment-service/pb"
	"payment-service/repository"
	"payment-service/routes"
	"payment-service/service"

	_ "payment-service/docs"

	"github.com/go-playground/validator"
	"github.com/labstack/echo/v4"
	echoSwagger "github.com/swaggo/echo-swagger"
	"google.golang.org/grpc"
)

func main() {
	config.LoadEnv()
	var jwtSecret = []byte(os.Getenv("JWT_SECRET"))
	// Init Mongo
	client, db, err := config.InitMongo()
	if err != nil {
		log.Fatal("MongoDB connection failed:", err)
	}
	defer client.Disconnect(context.TODO())

	// Init Layers
	repo := repository.NewMongoPaymentRepository(db)
	svc := service.NewPaymentService(repo)
	h := handler.NewPaymentHandler(svc)
	grpcHandler := grpcDelivery.NewPaymentGRPCHandler(svc)

	// --- Run gRPC Server ---
	go func() {
		lis, err := net.Listen("tcp", ":50051")
		if err != nil {
			log.Fatalf("Failed to listen: %v", err)
		}
		grpcServer := grpc.NewServer(
			grpc.UnaryInterceptor(middleware.UnaryJWTAuthInterceptor(jwtSecret)),
		)

		pb.RegisterPaymentServiceServer(grpcServer, grpcHandler)

		fmt.Println("🚀 gRPC Server running at :50051")
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("Failed to serve gRPC: %v", err)
		}
	}()

	// --- Run REST Server ---
	e := echo.New()
	e.Validator = &helpers.CustomValidator{Validator: validator.New()}
	routes.RegisterRoutes(e, h)

	// swagger
	e.GET("/swagger/*", echoSwagger.WrapHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}
	fmt.Println("💳 REST Server running at http://localhost:" + port)
	if err := e.Start(":" + port); err != nil {
		log.Fatal(err)
	}
}
