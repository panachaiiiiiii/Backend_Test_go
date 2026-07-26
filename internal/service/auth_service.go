package service

import (
	"backendTest/internal/auth"
	"backendTest/internal/model"
	"backendTest/internal/repository"
)

type AuthService interface {
	CreateStaff(username, password, hospital string) (*model.Staff, error)
	LoginStaff(username, password, hospital string) (string, error)
}

type authService struct {
	staffRepo repository.StaffRepository
}

func NewAuthService(staffRepo repository.StaffRepository) AuthService {
	return &authService{staffRepo: staffRepo}
}

func (s *authService) CreateStaff(username, password, hospital string) (*model.Staff, error) {
	_, err := s.staffRepo.FindByUsername(username)
	if err == nil {
		return nil, ErrUsernameExists
	}

	passwordHash, err := auth.HashPassword(password)
	if err != nil {
		return nil, err
	}

	staff := &model.Staff{
		Username:     username,
		PasswordHash: passwordHash,
		Hospital:     hospital,
	}

	if err := s.staffRepo.Create(staff); err != nil {
		return nil, err
	}

	return staff, nil
}

func (s *authService) LoginStaff(username, password, hospital string) (string, error) {
	staff, err := s.staffRepo.FindByUsername(username)
	if err != nil {
		return "", ErrInvalidCredentials
	}

	if staff.Hospital != hospital {
		return "", ErrInvalidCredentials
	}

	if !auth.CheckPassword(password, staff.PasswordHash) {
		return "", ErrInvalidCredentials
	}

	token, err := auth.GenerateToken(staff)
	if err != nil {
		return "", err
	}

	return token, nil
}

// Errors
var (
	ErrUsernameExists     = NewAppError("username already exists")
	ErrInvalidCredentials = NewAppError("invalid credentials")
)

type AppError struct {
	Message string
}

func NewAppError(message string) *AppError {
	return &AppError{Message: message}
}

func (e *AppError) Error() string {
	return e.Message
}
