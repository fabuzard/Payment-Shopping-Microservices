// @title Auth Service API
// @version 1.0
// @description Auth service API for managing authentication and user management
// @host localhost:8080
// @BasePath /
// @schemes http

package main

import (
	"auth-service/config"
	"auth-service/handler"
	"auth-service/repository"
	"auth-service/service"
	"context"
	"fmt"

	"log"
	"os"

	_ "auth-service/docs"

	"github.com/labstack/echo/v4"
	echoSwagger "github.com/swaggo/echo-swagger"
)

func main() {
	// 1. Load .env
	config.LoadEnv()

	// 2. Init MongoDB
	client, db, err := config.InitMongo()
	if err != nil {
		log.Fatal("MongoDB error:", err)
	}
	defer func() {
		if err := client.Disconnect(context.TODO()); err != nil {
			log.Println("Error disconnecting Mongo:", err)
		}
	}()

	authRepo := repository.NewAuthRepository(db)
	authService := service.NewAuthService(authRepo)
	authHandler := handler.NewAuthHandler(authService)

	// c := cron.New()
	// c.AddFunc("0 0 * * *", func() {
	// 	jobs.RunPlanetExpirationJob(db)
	// })

	// c.Start()

	// 6. Setup Echo server
	e := echo.New()

	// swagger
	e.GET("/swagger/*", echoSwagger.WrapHandler)

	// Endpoints

	e.POST("/register", authHandler.RegisterUser)
	e.POST("/login", authHandler.LoginUser)

	// 8. Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	fmt.Println("Program running at http://localhost:" + port)
	if err := e.Start(":" + port); err != nil {
		log.Fatal(err)
	}
}
