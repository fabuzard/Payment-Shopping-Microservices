package handler

import (
	"net/http"
	"payment-service/dto"
	"payment-service/model"
	"payment-service/service"

	"github.com/labstack/echo/v4"
)

type PaymentHandler struct {
	service service.PaymentService
}

func NewPaymentHandler(s service.PaymentService) *PaymentHandler {
	return &PaymentHandler{service: s}
}

func (h *PaymentHandler) Create(c echo.Context) error {
	var req dto.CreatePaymentRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "invalid request", Message: err.Error()})
	}
	if err := c.Validate(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "validation error", Message: err.Error()})
	}

	payment := &model.Payment{
		Email:  req.Email,
		Amount: req.Amount,
	}

	created, err := h.service.Create(payment)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "failed to create payment", Message: err.Error()})
	}

	res := dto.PaymentResponse{
		ID:     created.ID,
		Email:  created.Email,
		Amount: created.Amount,
		Status: created.Status,
	}
	return c.JSON(http.StatusCreated, res)
}
