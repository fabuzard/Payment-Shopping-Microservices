package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"payment-service/model"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
)

// ---- Mock service implementing the PaymentService interface ----

type MockPaymentService struct{}

func (m *MockPaymentService) Create(p *model.Payment) (*model.Payment, error) {
	return &model.Payment{
		ID:     "abc123",
		Email:  p.Email,
		Amount: p.Amount,
		Status: "pending",
	}, nil
}

// ---- Fake validator (returns nil to simulate always passing) ----

type fakeValidator struct{}

func (v *fakeValidator) Validate(i interface{}) error {
	return nil
}

// ---- Unit test for Create ----

func TestPaymentHandler_Create(t *testing.T) {
	e := echo.New()
	e.Validator = &fakeValidator{}

	handler := &PaymentHandler{
		service: &MockPaymentService{},
	}

	t.Run("success", func(t *testing.T) {
		body := `{"email":"test@example.com","amount":10000}`
		req := httptest.NewRequest(http.MethodPost, "/payments", strings.NewReader(body))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		rec := httptest.NewRecorder()

		c := e.NewContext(req, rec)

		err := handler.Create(c)

		assert.NoError(t, err)
		assert.Equal(t, http.StatusCreated, rec.Code)
		assert.Contains(t, rec.Body.String(), "test@example.com")
		assert.Contains(t, rec.Body.String(), "pending")
	})

	t.Run("invalid json", func(t *testing.T) {
		body := `invalid-json`
		req := httptest.NewRequest(http.MethodPost, "/payments", strings.NewReader(body))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		rec := httptest.NewRecorder()

		c := e.NewContext(req, rec)

		err := handler.Create(c)

		assert.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, rec.Code)
		assert.Contains(t, rec.Body.String(), "invalid request")
	})

	t.Run("validation failed", func(t *testing.T) {
		// override validator temporarily to force validation error
		e.Validator = &failingValidator{}

		body := `{"email":"","amount":0}`
		req := httptest.NewRequest(http.MethodPost, "/payments", strings.NewReader(body))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)

		err := handler.Create(c)

		assert.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, rec.Code)
		assert.Contains(t, rec.Body.String(), "validation error")
	})
}

// Test is implemented in ./delivery/grpc/payment_grpc_handler_test.go
func (m *MockPaymentService) DeletePaymentByID(id string) error {
	return nil
}

func (m *MockPaymentService) GetAllPayments() ([]*model.Payment, error) {
	return nil, nil
}

func (m *MockPaymentService) GetPaymentByID(id string) (*model.Payment, error) {
	return nil, nil
}

type failingValidator struct{}

func (v *failingValidator) Validate(i interface{}) error {
	return echo.NewHTTPError(http.StatusBadRequest, "validation error")
}
