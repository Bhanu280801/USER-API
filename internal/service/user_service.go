package service

import (
	"context"
	"time"

	"go.uber.org/zap"

	"github.com/Bhanu280801/user-api/db/sqlc"
	"github.com/Bhanu280801/user-api/internal/logger"
	"github.com/Bhanu280801/user-api/internal/models"
	"github.com/Bhanu280801/user-api/internal/repository"
)

// UserService contains the business logic for user operations.
type UserService struct {
	repo *repository.UserRepository
}

// NewUserService creates a new UserService.
func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

// CreateUser validates input, persists a new user, and returns the response DTO.
func (s *UserService) CreateUser(ctx context.Context, req models.CreateUserRequest) (*models.UserResponse, error) {
	dob, err := time.Parse("2006-01-02", req.Dob)
	if err != nil {
		return nil, err
	}

	user, err := s.repo.Create(ctx, sqlc.CreateUserParams{
		Name: req.Name,
		Dob:  dob,
	})
	if err != nil {
		logger.Log.Error("failed to create user", zap.Error(err))
		return nil, err
	}

	logger.Log.Info("user created",
		zap.Int32("id", user.ID),
		zap.String("name", user.Name),
	)

	return &models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		Dob:  user.Dob.Format("2006-01-02"),
	}, nil
}

// GetUser fetches a user by ID and calculates their age dynamically.
func (s *UserService) GetUser(ctx context.Context, id int32) (*models.UserResponse, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	age := models.CalculateAge(user.Dob)
	return &models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		Dob:  user.Dob.Format("2006-01-02"),
		Age:  &age,
	}, nil
}

// ListUsers fetches a paginated list of users with their ages calculated dynamically.
func (s *UserService) ListUsers(ctx context.Context, limit, offset int32) ([]models.UserResponse, error) {
	users, err := s.repo.List(ctx, sqlc.ListUsersParams{
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		logger.Log.Error("failed to list users", zap.Error(err))
		return nil, err
	}

	result := make([]models.UserResponse, 0, len(users))
	for _, u := range users {
		age := models.CalculateAge(u.Dob)
		result = append(result, models.UserResponse{
			ID:   u.ID,
			Name: u.Name,
			Dob:  u.Dob.Format("2006-01-02"),
			Age:  &age,
		})
	}

	return result, nil
}

// UpdateUser modifies an existing user and returns the updated response DTO.
func (s *UserService) UpdateUser(ctx context.Context, id int32, req models.UpdateUserRequest) (*models.UserResponse, error) {
	dob, err := time.Parse("2006-01-02", req.Dob)
	if err != nil {
		return nil, err
	}

	user, err := s.repo.Update(ctx, sqlc.UpdateUserParams{
		Name: req.Name,
		Dob:  dob,
		ID:   id,
	})
	if err != nil {
		logger.Log.Error("failed to update user", zap.Error(err), zap.Int32("id", id))
		return nil, err
	}

	logger.Log.Info("user updated", zap.Int32("id", user.ID))

	return &models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		Dob:  user.Dob.Format("2006-01-02"),
	}, nil
}

// DeleteUser removes a user by their ID.
func (s *UserService) DeleteUser(ctx context.Context, id int32) error {
	// Check if user exists first so we can return an error if not found
	_, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	err = s.repo.Delete(ctx, id)
	if err != nil {
		logger.Log.Error("failed to delete user", zap.Error(err), zap.Int32("id", id))
		return err
	}

	logger.Log.Info("user deleted", zap.Int32("id", id))
	return nil
}
