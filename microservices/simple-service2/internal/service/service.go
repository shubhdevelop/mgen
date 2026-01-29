package service

import (
	"context"

	"go.uber.org/zap"

	"github.com/shubhdevelop/simple-service2/internal/client"
	"github.com/shubhdevelop/simple-service2/internal/repository"
	"github.com/shubhdevelop/simple-service2/internal/types"
)

// UserService handles business logic for UserService
type UserService interface {
	CreateUser(ctx context.Context, input *types.CreateUserRequest) (*types.UserResponse, error)
	GetUser(ctx context.Context, id string) (*types.UserResponse, error)
	UpdateUser(ctx context.Context, id string, data *types.UpdateUserRequest) (*types.UserResponse, error)
}

// userservice implements UserService
type userservice struct {
	logger *zap.Logger
	userrepository repository.UserRepository
	billingclient *client.BillingClient
}

// NewUserService creates a new UserService
func NewUserService(logger *zap.Logger, userrepository repository.UserRepository, billingclient *client.BillingClient) UserService {
	return &userservice{
		logger: logger,
		userrepository: userrepository,
		billingclient: billingclient,
	}
}


func (s *userservice) CreateUser(ctx context.Context, input *types.CreateUserRequest) (*types.UserResponse, error) {
	s.logger.Info("CreateUser called")

	// TODO: Implement business logic
	
	// Create user in repository
	user, err := s.userrepository.Create(ctx, input)
	if err != nil {
		return nil, err
	}

	// Get billing status
	billingStatus, err := s.billingclient.GetBillingStatus(ctx, user.ID)
	if err != nil {
		s.logger.Warn("failed to get billing status", zap.Error(err))
		billingStatus = "unknown"
	}

	return &types.UserResponse{
		Id:            user.ID,
		Email:         user.Email,
		BillingStatus: billingStatus,
		CreatedAt:     user.CreatedAt,
	}, nil
	
}

func (s *userservice) GetUser(ctx context.Context, id string) (*types.UserResponse, error) {
	s.logger.Info("GetUser called")

	// TODO: Implement business logic
	
	// Get user from repository
	user, err := s.userrepository.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Get billing status
	billingStatus, err := s.billingclient.GetBillingStatus(ctx, user.ID)
	if err != nil {
		s.logger.Warn("failed to get billing status", zap.Error(err))
		billingStatus = "unknown"
	}

	return &types.UserResponse{
		Id:            user.ID,
		Email:         user.Email,
		BillingStatus: billingStatus,
		CreatedAt:     user.CreatedAt,
	}, nil
	
}

func (s *userservice) UpdateUser(ctx context.Context, id string, data *types.UpdateUserRequest) (*types.UserResponse, error) {
	s.logger.Info("UpdateUser called")

	// TODO: Implement business logic
	
	// Update user in repository
	user, err := s.userrepository.Update(ctx, id, data)
	if err != nil {
		return nil, err
	}

	// Get billing status
	billingStatus, err := s.billingclient.GetBillingStatus(ctx, user.ID)
	if err != nil {
		s.logger.Warn("failed to get billing status", zap.Error(err))
		billingStatus = "unknown"
	}

	return &types.UserResponse{
		Id:            user.ID,
		Email:         user.Email,
		BillingStatus: billingStatus,
		CreatedAt:     user.CreatedAt,
	}, nil
	
}



