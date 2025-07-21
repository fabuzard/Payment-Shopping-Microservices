package grpc

import (
	"context"
	"payment-service/model"
	"payment-service/pb"
	"payment-service/service"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type PaymentGRPCHandler struct {
	pb.UnimplementedPaymentServiceServer
	paymentService service.PaymentService
}

func NewPaymentGRPCHandler(paymentService service.PaymentService) *PaymentGRPCHandler {
	return &PaymentGRPCHandler{paymentService: paymentService}
}

// GRPC create payment
func (h *PaymentGRPCHandler) CreatePayment(ctx context.Context, req *pb.CreatePaymentRequest) (*pb.CreatePaymentResponse, error) {
	if req.GetEmail() == "" || req.GetAmount() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "email and amount are required")
	}
	payment := &model.Payment{
		Email:  req.GetEmail(),
		Amount: req.GetAmount(),
	}
	created, err := h.paymentService.Create(payment)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to create payment")
	}
	return &pb.CreatePaymentResponse{
		Payment: &pb.Payment{
			Id:        created.ID,
			Email:     created.Email,
			Status:    created.Status,
			Amount:    created.Amount,
			CreatedAt: created.CreatedAt.Format(time.RFC3339),
		},
	}, nil
}

// GRPC get all payments

func (h *PaymentGRPCHandler) GetPayments(ctx context.Context, req *pb.GetPaymentsRequest) (*pb.GetPaymentsResponse, error) {

	payments, err := h.paymentService.GetAllPayments()
	if err != nil {
		return nil, status.Error(codes.Internal, "could not fetch payments")
	}

	res := []*pb.Payment{}
	for _, p := range payments {
		res = append(res, &pb.Payment{
			Id:        p.ID,
			Email:     p.Email,
			Status:    p.Status,
			Amount:    p.Amount,
			CreatedAt: p.CreatedAt.Format(time.RFC3339),
		})
	}

	return &pb.GetPaymentsResponse{Payments: res}, nil
}

// GRPC get payment by ID
func (h *PaymentGRPCHandler) GetPaymentByID(ctx context.Context, req *pb.GetPaymentByIDRequest) (*pb.GetPaymentByIDResponse, error) {

	payment, err := h.paymentService.GetPaymentByID(req.GetId())
	if err != nil {
		return nil, status.Error(codes.NotFound, "payment not found")
	}

	return &pb.GetPaymentByIDResponse{
		Payment: &pb.Payment{
			Id:        payment.ID,
			Email:     payment.Email,
			Status:    payment.Status,
			Amount:    payment.Amount,
			CreatedAt: payment.CreatedAt.Format(time.RFC3339),
		},
	}, nil
}

// GRPC delete payment by ID
func (h *PaymentGRPCHandler) DeletePaymentByID(ctx context.Context, req *pb.DeletePaymentByIDRequest) (*pb.DeletePaymentByIDResponse, error) {

	err := h.paymentService.DeletePaymentByID(req.GetId())
	if err != nil {
		return nil, status.Error(codes.NotFound, "failed to delete payment")
	}

	return &pb.DeletePaymentByIDResponse{
		Success: true,
	}, nil
}
