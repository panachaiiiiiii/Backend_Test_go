package tests

import (
	"backendTest/internal/auth"
	"backendTest/internal/model"
	"backendTest/internal/service"
	"testing"

	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
)

// MockStaffRepository is a mock implementation of StaffRepository
type MockStaffRepository struct {
	staffs map[string]*model.Staff
}

func NewMockStaffRepository() *MockStaffRepository {
	return &MockStaffRepository{
		staffs: make(map[string]*model.Staff),
	}
}

func (m *MockStaffRepository) Create(staff *model.Staff) error {
	m.staffs[staff.Username] = staff
	return nil
}

func (m *MockStaffRepository) FindByUsername(username string) (*model.Staff, error) {
	staff, exists := m.staffs[username]
	if !exists {
		return nil, gorm.ErrRecordNotFound
	}
	return staff, nil
}

func (m *MockStaffRepository) FindByID(id uint) (*model.Staff, error) {
	for _, staff := range m.staffs {
		if staff.ID == id {
			return staff, nil
		}
	}
	return nil, gorm.ErrRecordNotFound
}

func TestCreateStaff_Success(t *testing.T) {
	mockRepo := NewMockStaffRepository()
	authService := service.NewAuthService(mockRepo)

	auth.InitJWT("test-secret")

	staff, err := authService.CreateStaff("testuser", "password123", "HospitalA")

	assert.NoError(t, err)
	assert.NotNil(t, staff)
	assert.Equal(t, "testuser", staff.Username)
	assert.Equal(t, "HospitalA", staff.Hospital)
	assert.NotEmpty(t, staff.PasswordHash)
}

func TestCreateStaff_DuplicateUsername(t *testing.T) {
	mockRepo := NewMockStaffRepository()
	authService := service.NewAuthService(mockRepo)

	auth.InitJWT("test-secret")

	_, err := authService.CreateStaff("testuser", "password123", "HospitalA")
	assert.NoError(t, err)

	_, err = authService.CreateStaff("testuser", "password456", "HospitalA")
	assert.Error(t, err)
	assert.Equal(t, service.ErrUsernameExists, err)
}

func TestLoginStaff_Success(t *testing.T) {
	mockRepo := NewMockStaffRepository()
	authService := service.NewAuthService(mockRepo)

	auth.InitJWT("test-secret")

	_, err := authService.CreateStaff("testuser", "password123", "HospitalA")
	assert.NoError(t, err)

	token, err := authService.LoginStaff("testuser", "password123", "HospitalA")
	assert.NoError(t, err)
	assert.NotEmpty(t, token)
}

func TestLoginStaff_InvalidCredentials(t *testing.T) {
	mockRepo := NewMockStaffRepository()
	authService := service.NewAuthService(mockRepo)

	auth.InitJWT("test-secret")

	_, err := authService.LoginStaff("nonexistent", "wrongpass", "HospitalA")
	assert.Error(t, err)
	assert.Equal(t, service.ErrInvalidCredentials, err)
}

func TestLoginStaff_WrongHospital(t *testing.T) {
	mockRepo := NewMockStaffRepository()
	authService := service.NewAuthService(mockRepo)

	auth.InitJWT("test-secret")

	_, err := authService.CreateStaff("testuser", "password123", "HospitalA")
	assert.NoError(t, err)

	_, err = authService.LoginStaff("testuser", "password123", "HospitalB")
	assert.Error(t, err)
	assert.Equal(t, service.ErrInvalidCredentials, err)
}
