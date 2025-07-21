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
