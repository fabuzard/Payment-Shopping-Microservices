package handlers

import (
	"bytes"
	"io"
	"net/http"

	"github.com/labstack/echo/v4"
)

func LoginHandler(c echo.Context) error {
	authURL := "http://localhost:8080/login" // This points to auth-service

	// Read request body
	reqBody, err := io.ReadAll(c.Request().Body)
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid request body"})
	}

	// Forward the request to auth-service
	resp, err := http.Post(authURL, "application/json", bytes.NewBuffer(reqBody))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Auth service unavailable"})
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	return c.Blob(resp.StatusCode, "application/json", respBody)
}

func RegisterHandler(c echo.Context) error {
	authURL := "http://localhost:8080/register" // Points to auth-service

	// Read request body
	reqBody, err := io.ReadAll(c.Request().Body)
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid request body"})
	}

	// Forward the request to auth-service
	resp, err := http.Post(authURL, "application/json", bytes.NewBuffer(reqBody))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Auth service unavailable"})
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	return c.Blob(resp.StatusCode, "application/json", respBody)
}
