package services

import (
	"context"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/siddharthrepo/MovieMania/Server/MagicStreamMovieServer/models"
	"github.com/siddharthrepo/MovieMania/Server/MagicStreamMovieServer/repositories"
	"go.mongodb.org/mongo-driver/v2/bson"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	repo      *repositories.UserRepository
	validator *validator.Validate
}

func NewUserService(repo *repositories.UserRepository) *UserService {
	return &UserService{
		repo:      repo,
		validator: validator.New(),
	}
}

func (s *UserService) RegisterUser(ctx context.Context, user models.User) error {
	if err := s.validator.Struct(user); err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(ctx, 100*time.Second)
	defer cancel()

	// Check if email already exists
	exists, err := s.repo.EmailExists(ctx, user.Email)
	if err != nil {
		return err
	}
	if exists {
		return &CustomError{Code: "EMAIL_EXISTS", Message: "User already exists"}
	}

	// Hash password
	hashedPassword, err := s.hashPassword(user.Password)
	if err != nil {
		return err
	}

	// Set user fields
	user.UserID = bson.NewObjectID().Hex()
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()
	user.Password = hashedPassword

	_, err = s.repo.Create(ctx, user)
	if err != nil {
		return err
	}

	return nil
}

func (s *UserService) LoginUser(ctx context.Context, email string, password string) (*models.User, error) {
	if email == "" || password == "" {
		return nil, &CustomError{Code: "INVALID_CREDENTIALS", Message: "Email and password are required"}
	}

	ctx, cancel := context.WithTimeout(ctx, 100*time.Second)
	defer cancel()

	user, err := s.repo.FindByEmail(ctx, email)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, &CustomError{Code: "INVALID_CREDENTIALS", Message: "Invalid email or password"}
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, &CustomError{Code: "INVALID_PASSWORD", Message: "Wrong password"}
	}

	return user, nil
}

func (s *UserService) UpdateUserTokens(ctx context.Context, userID string, token string, refreshToken string) error {
	if userID == "" {
		return &CustomError{Code: "USER_ID_REQUIRED", Message: "User ID is required"}
	}

	ctx, cancel := context.WithTimeout(ctx, 100*time.Second)
	defer cancel()

	return s.repo.UpdateTokens(ctx, userID, token, refreshToken)
}

func (s *UserService) GetUserByID(ctx context.Context, userID string) (*models.User, error) {
	if userID == "" {
		return nil, &CustomError{Code: "USER_ID_REQUIRED", Message: "User ID is required"}
	}

	ctx, cancel := context.WithTimeout(ctx, 100*time.Second)
	defer cancel()

	return s.repo.FindByID(ctx, userID)
}

// Helper functions
func (s *UserService) hashPassword(password string) (string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashedPassword), nil
}

