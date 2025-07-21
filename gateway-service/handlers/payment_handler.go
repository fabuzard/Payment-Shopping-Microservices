package handlers

import (
	"context"
	"net/http"

	"gateway-service/pb" // update if needed

	"github.com/labstack/echo/v4"
	"google.golang.org/grpc/metadata"
)

type PaymentHandler struct {
	PaymentClient pb.PaymentServiceClient
}

func NewPaymentHandler(client pb.PaymentServiceClient) *PaymentHandler {
	return &PaymentHandler{PaymentClient: client}
}

// CreatePayment godoc
// @Summary Create a new payment
// @Description Create a payment (requires JWT)
// @Tags Payments
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param payment body dto.CreatePaymentRequest true "Payment request"
// @Success 201 {object} dto.PaymentResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /payments [post]
func (h *PaymentHandler) CreatePayment(c echo.Context) error {
	// Decode request
	req := new(pb.CreatePaymentRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}

	// Get the Authorization header from REST request
	authHeader := c.Request().Header.Get("Authorization")
	if authHeader == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "authorization header is missing"})
	}

	// Add header to gRPC metadata
	md := metadata.New(map[string]string{
		"authorization": authHeader,
	})
	ctx := metadata.NewOutgoingContext(context.Background(), md)

	// Call gRPC with context containing metadata
	res, err := h.PaymentClient.CreatePayment(ctx, req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, res)
}

// GetPayments godoc
// @Summary Get all payments
// @Description Retrieve all payments for the authenticated user (requires JWT)
// @Tags Payments
// @Produce json
// @Security BearerAuth
// @Success 200 {object} dto.PaymentResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /payments [get]
func (h *PaymentHandler) GetPayments(c echo.Context) error {
	authHeader := c.Request().Header.Get("Authorization")
	if authHeader == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "authorization header is missing"})
	}

	md := metadata.New(map[string]string{
		"authorization": authHeader,
	})
	ctx := metadata.NewOutgoingContext(context.Background(), md)

	req := &pb.GetPaymentsRequest{}

	res, err := h.PaymentClient.GetPayments(ctx, req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, res)
}

// GetPaymentByID godoc
// @Summary Get a payment by ID
// @Description Retrieve a specific payment by its ID (requires JWT)
// @Tags Payments
// @Produce json
// @Security BearerAuth
// @Param id path string true "Payment ID"
// @Success 200 {object} dto.PaymentResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /payments/{id} [get]
func (h *PaymentHandler) GetPaymentByID(c echo.Context) error {
	authHeader := c.Request().Header.Get("Authorization")
	if authHeader == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "authorization header is missing"})
	}

	md := metadata.New(map[string]string{
		"authorization": authHeader,
	})
	ctx := metadata.NewOutgoingContext(context.Background(), md)

	id := c.Param("id")
	if id == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "missing payment ID"})
	}

	req := &pb.GetPaymentByIDRequest{
		Id: id,
	}

	res, err := h.PaymentClient.GetPaymentByID(ctx, req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, res)
}

// DeletePaymentByID godoc
// @Summary Delete a payment by ID
// @Description Delete a specific payment by its ID (requires JWT)
// @Tags Payments
// @Produce json
// @Security BearerAuth
// @Param id path string true "Payment ID"
// @Success 200 {object} dto.PaymentResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /payments/{id} [delete]
func (h *PaymentHandler) DeletePaymentByID(c echo.Context) error {
	authHeader := c.Request().Header.Get("Authorization")
	if authHeader == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "authorization header is missing"})
	}

	md := metadata.New(map[string]string{
		"authorization": authHeader,
	})
	ctx := metadata.NewOutgoingContext(context.Background(), md)

	id := c.Param("id")
	if id == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "missing payment ID"})
	}

	req := &pb.DeletePaymentByIDRequest{
		Id: id,
	}

	res, err := h.PaymentClient.DeletePaymentByID(ctx, req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, res)
}
