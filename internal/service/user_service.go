package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"go_task_api/internal/auth"
	"go_task_api/internal/model"
	"go_task_api/internal/repository"
	"go_task_api/internal/validation"

	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	repo   *repository.UserRepository
	logger *slog.Logger
}

var ErrInvalidUserInput = errors.New("name, email, and password are required")

func NewUserService(repo *repository.UserRepository, logger *slog.Logger) *UserService {
	return &UserService{
		repo:   repo,
		logger: logger,
	}
}

func (u *UserService) Register(ctx context.Context, name, email, password string) (*model.User, error) {
	name = strings.TrimSpace(name)
	email = strings.ToLower(strings.TrimSpace(email))
	password = strings.TrimSpace(password)

	// if name == "" || password == "" || email == "" {
	// 	return nil, ErrInvalidUserInput
	// }

	// if len(password) < 8 {
	// 	return nil, errors.New("password must contain at least 8 characters")
	// }
	err := validation.ValidateLength("name", name, 4, 52)
	if err != nil {
		return nil, err
	}

	err = validation.ValidateEmail(email)

	if err != nil {
		return nil, err
	}

	err = validation.ValidateLength("password", password, 8, 72)
	if err != nil {
		return nil, err
	}

	passwordHash, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		u.logger.Error("Failed to hash password", "error", err)
		return nil, fmt.Errorf("hash : %w", err)
	}

	user, err := u.repo.CreateUser(ctx, name, email, string(passwordHash))

	if err != nil {
		u.logger.Error("Failed to register user", "error", err)
		return nil, fmt.Errorf("register user: %w", err)
	}

	u.logger.Info("User registered successfully", "user_id", user.ID)

	return user, nil

}

func (u *UserService) Login(ctx context.Context, email string, password string) (*model.User, string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	password = strings.TrimSpace(password)

	err := validation.ValidateEmail(email)

	if err != nil {
		return nil, "", err
	}

	err = validation.ValidateLength("password", password, 8, 72)
	if err != nil {
		return nil, "", err
	}

	user, err := u.repo.GetUserByEmail(ctx, email)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			u.logger.Warn("Invalid login credentials")
			return nil, "", errors.New("invalid email or password")
		}
		u.logger.Error("Failed to find user", "error", err)
		return nil, "", fmt.Errorf("find user: %w", err)
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))

	if err != nil {
		u.logger.Warn("Invalid login credentials", "user_id", user.ID)
		return nil, "", errors.New("invalid email or password")
	}

	token, err := auth.GenerateToken(user.ID)

	if err != nil {
		u.logger.Error("Failed to generate token", "user_id", user.ID, "error", err)
		return nil, "", fmt.Errorf("generate token : %w", err)
	}

	u.logger.Info("User login successful", "user_id", user.ID)

	return user, token, nil

}
