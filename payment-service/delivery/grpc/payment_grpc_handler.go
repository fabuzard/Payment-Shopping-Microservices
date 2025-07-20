package grpc

import (
	"context"
	"payment-service/helpers"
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
func (h *PaymentGRPCHandler) GetPayments(ctx context.Context, req *pb.GetPaymentsRequest) (*pb.GetPaymentsResponse, error) {
	_, err := helpers.ExtractUserIDFromToken(ctx)

	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "invalid token")
	}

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

func (h *PaymentGRPCHandler) GetPaymentByID(ctx context.Context, req *pb.GetPaymentByIDRequest) (*pb.GetPaymentByIDResponse, error) {
	_, err := helpers.ExtractUserIDFromToken(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "invalid token")
	}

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

func (h *PaymentGRPCHandler) DeletePaymentByID(ctx context.Context, req *pb.DeletePaymentByIDRequest) (*pb.DeletePaymentByIDResponse, error) {
	_, err := helpers.ExtractUserIDFromToken(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "invalid token")
	}

	err = h.paymentService.DeletePaymentByID(req.GetId())
	if err != nil {
		return nil, status.Error(codes.NotFound, "failed to delete payment")
	}

	return &pb.DeletePaymentByIDResponse{
		Success: true,
	}, nil
}
