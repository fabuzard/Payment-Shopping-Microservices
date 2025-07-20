package grpc_test

import (
	"context"

	"payment-service/delivery/grpc"
	"payment-service/model"
	"payment-service/pb"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// Mock testing handler grpc
type mockPaymentService struct{}

func (m *mockPaymentService) Create(payment *model.Payment) (*model.Payment, error) {
	return &model.Payment{}, nil
}

func (m *mockPaymentService) GetAllPayments() ([]*model.Payment, error) {
	return []*model.Payment{
		{
			ID:        "1",
			Email:     "test@example.com",
			Amount:    100.0,
			Status:    "success",
			CreatedAt: time.Now(),
		},
	}, nil
}

func (m *mockPaymentService) GetPaymentByID(id string) (*model.Payment, error) {
	return &model.Payment{
		ID:        id,
		Email:     "test@example.com",
		Amount:    150.0,
		Status:    "success",
		CreatedAt: time.Now(),
	}, nil
}

func (m *mockPaymentService) DeletePaymentByID(id string) error {
	return nil
}

// Test for GetPayments

func TestGetPayments_Success(t *testing.T) {
	handler := grpc.NewPaymentGRPCHandler(&mockPaymentService{})

	req := &pb.GetPaymentsRequest{}
	ctx := context.Background()

	resp, err := handler.GetPayments(ctx, req)

	assert.NoError(t, err)
	assert.Len(t, resp.Payments, 1)
	assert.Equal(t, "test@example.com", resp.Payments[0].Email)
}

// test for GetPaymentByID
func TestGetPaymentByID_Success(t *testing.T) {
	handler := grpc.NewPaymentGRPCHandler(&mockPaymentService{})

	req := &pb.GetPaymentByIDRequest{Id: "123"}
	ctx := context.Background()

	resp, err := handler.GetPaymentByID(ctx, req)

	assert.NoError(t, err)
	assert.Equal(t, "123", resp.Payment.Id)
	assert.Equal(t, "test@example.com", resp.Payment.Email)
}

// test for DeletePaymentByID
func TestDeletePaymentByID_Success(t *testing.T) {
	handler := grpc.NewPaymentGRPCHandler(&mockPaymentService{})

	req := &pb.DeletePaymentByIDRequest{Id: "123"}
	ctx := context.Background()

	resp, err := handler.DeletePaymentByID(ctx, req)

	assert.NoError(t, err)
	assert.True(t, resp.Success)
}
