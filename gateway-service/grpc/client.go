package grpc

import (
	"gateway-service/pb" // adjust if your generated gRPC Go files are in a different path
	"log"

	"google.golang.org/grpc"
)

func NewPaymentServiceClient(address string) (pb.PaymentServiceClient, error) {
	conn, err := grpc.Dial(address, grpc.WithInsecure()) // use grpc.WithTransportCredentials if using TLS
	if err != nil {
		log.Printf("Failed to dial gRPC server: %v", err)
		return nil, err
	}
	client := pb.NewPaymentServiceClient(conn)
	return client, nil
}
