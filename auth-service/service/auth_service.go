package service

import (
	"auth-service/dto"
	"auth-service/model"
	"auth-service/repository"
	"fmt"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type AuthService interface {
	CreateUser(user *dto.RegisterRequest) (*model.User, error)
	GetUserByEmail(email string) (*model.User, error)
}

type authService struct {
	authRepo repository.AuthRepository
}

func NewAuthService(authRepo repository.AuthRepository) AuthService {
	return &authService{authRepo}
}

func (s *authService) CreateUser(user *dto.RegisterRequest) (*model.User, error) {
	if user.Email == "" || user.Password == "" || user.Name == "" {
		return nil, fmt.Errorf("all fields are required")
	}

	newUser := &model.User{
		ID:       primitive.NewObjectID(),
		Email:    user.Email,
		Password: user.Password,
		Name:     user.Name,
	}
	createdUser, err := s.authRepo.CreateUser(newUser)
	if err != nil {
		return nil, fmt.Errorf("error creating user: %v", err)
	}
	return createdUser, nil
}

func (s *authService) GetUserByEmail(email string) (*model.User, error) {
	if email == "" {
		return nil, fmt.Errorf("email is required")
	}
	user, err := s.authRepo.GetUserByEmail(email)
	if err != nil {
		return nil, fmt.Errorf("error fetching user: %v", err)
	}
	return user, nil
}
