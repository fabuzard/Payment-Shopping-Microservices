package service

import (
	"errors"
	"fmt"
	"payment-service/model"
	"payment-service/repository"
)

type PaymentService interface {
	Create(payment *model.Payment) (*model.Payment, error)
	GetAllPayments() ([]*model.Payment, error)
	GetPaymentByID(id string) (*model.Payment, error)
	DeletePaymentByID(id string) error
}

type paymentService struct {
	repo repository.PaymentRepository
}

func NewPaymentService(repo repository.PaymentRepository) PaymentService {
	return &paymentService{repo: repo}
}

func (s *paymentService) Create(payment *model.Payment) (*model.Payment, error) {
	if payment.Email == "" || payment.Amount <= 0 {
		return nil, errors.New("email and amount are required")
	}

	payment.Status = "success" // Atau "pending" jika akan diverifikasi

	created, err := s.repo.Create(payment)
	if err != nil {
		return nil, fmt.Errorf("failed to create payment: %w", err)
	}
	return created, nil
}

func (s *paymentService) GetAllPayments() ([]*model.Payment, error) {
	return s.repo.GetAll()
}

func (s *paymentService) GetPaymentByID(id string) (*model.Payment, error) {
	return s.repo.GetByID(id)
}

func (s *paymentService) DeletePaymentByID(id string) error {
	return s.repo.DeleteByID(id)
}
