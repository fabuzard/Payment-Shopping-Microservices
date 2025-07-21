package handlers

import (
	"bytes"
	"io"
	"net/http"
	"os"

	"github.com/labstack/echo/v4"
)

// LoginHandler godoc
// @Summary      Login user
// @Description  Forwards login request to auth-service
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        credentials body map[string]string true "User credentials"
// @Success      200 {object} map[string]interface{}
// @Failure      400 {object} map[string]string
// @Failure      500 {object} map[string]string
// @Router       /login [post]
func LoginHandler(c echo.Context) error {
	authURL := os.Getenv("AUTH_SERVICE_ADDR") + "/login" // This points to auth-service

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

// RegisterHandler godoc
// @Summary      Register user
// @Description  Forwards registration request to auth-service
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        registration body map[string]string true "User registration"
// @Success      201 {object} map[string]interface{}
// @Failure      400 {object} map[string]string
// @Failure      500 {object} map[string]string
// @Router       /register [post]
func RegisterHandler(c echo.Context) error {
	authURL := os.Getenv("AUTH_SERVICE_ADDR") + "/register"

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
