package grpc

import (
	"log"
	"net"
	pb "payment-service/pb"
	"payment-service/service"

	"google.golang.org/grpc"
)

// Setup and start the grpc server
func StartGRPCServer(paymentService service.PaymentService) {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterPaymentServiceServer(grpcServer, &PaymentGRPCHandler{
		paymentService: paymentService,
	})

	log.Println("gRPC PaymentService listening on :50051")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
