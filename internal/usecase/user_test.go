package usecase

import (
	"context"
	"testing"
	"time"

	"gits-interview/internal/domain"
	"gits-interview/pkg/logger"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"golang.org/x/crypto/bcrypt"
)

// Init logger for test
func init() {
	logger.InitLogger()
}

// MockUserRepo
type MockUserRepo struct {
	mock.Mock
}

func (m *MockUserRepo) Create(ctx context.Context, user *domain.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepo) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) != nil {
		return args.Get(0).(*domain.User), args.Error(1)
	}
	return nil, args.Error(1)
}

// MockJWTService
type MockJWTService struct {
	mock.Mock
}

func (m *MockJWTService) GenerateToken(user *domain.User) (string, error) {
	args := m.Called(user)
	return args.String(0), args.Error(1)
}

func (m *MockJWTService) ValidateToken(tokenStr string) (*jwt.Token, error) {
	args := m.Called(tokenStr)
	if args.Get(0) != nil {
		return args.Get(0).(*jwt.Token), args.Error(1)
	}
	return nil, args.Error(1)
}

func TestUserUsecase_Register_Success(t *testing.T) {
	mockRepo := new(MockUserRepo)
	mockJWT := new(MockJWTService)

	usecase := NewUserUsecase(mockRepo, mockJWT)

	req := &domain.UserRegistrationRequest{
		Email:    "test@example.com",
		Password: "password123",
	}

	// Mocking FindByEmail to return nil (user doesn't exist)
	mockRepo.On("FindByEmail", mock.Anything, req.Email).Return(nil, nil)

	// Mocking Create
	mockRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.User")).Return(nil)

	user, err := usecase.Register(context.Background(), req)

	assert.NoError(t, err)
	assert.NotNil(t, user)
	assert.Equal(t, req.Email, user.Email)
	mockRepo.AssertExpectations(t)
}

func TestUserUsecase_Register_EmailExists(t *testing.T) {
	mockRepo := new(MockUserRepo)
	mockJWT := new(MockJWTService)

	usecase := NewUserUsecase(mockRepo, mockJWT)

	req := &domain.UserRegistrationRequest{
		Email:    "test@example.com",
		Password: "password123",
	}

	existingUser := &domain.User{
		ID:        uuid.New(),
		Email:     req.Email,
		CreatedAt: time.Now(),
	}

	// Mocking FindByEmail to return existing user
	mockRepo.On("FindByEmail", mock.Anything, req.Email).Return(existingUser, nil)

	user, err := usecase.Register(context.Background(), req)

	assert.Error(t, err)
	assert.Nil(t, user)

	appErr, ok := domain.IsAppError(err)
	assert.True(t, ok)
	assert.Equal(t, domain.ErrConflict, appErr.Type)

	mockRepo.AssertExpectations(t)
}

func TestUserUsecase_Login_Success(t *testing.T) {
	mockRepo := new(MockUserRepo)
	mockJWT := new(MockJWTService)

	usecase := NewUserUsecase(mockRepo, mockJWT)

	req := &domain.UserLoginRequest{
		Email:    "test@example.com",
		Password: "password123",
	}

	// Hash password as it would be inside DB
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	dbUser := &domain.User{
		ID:        uuid.New(),
		Email:     req.Email,
		Password:  string(hashedPassword),
		CreatedAt: time.Now(),
	}

	mockRepo.On("FindByEmail", mock.Anything, req.Email).Return(dbUser, nil)
	mockJWT.On("GenerateToken", dbUser).Return("mocked.jwt.token", nil)

	resp, err := usecase.Login(context.Background(), req)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, "mocked.jwt.token", resp.Token)
	assert.Equal(t, dbUser.ID, resp.User.ID)

	mockRepo.AssertExpectations(t)
	mockJWT.AssertExpectations(t)
}

func TestUserUsecase_Login_InvalidPassword(t *testing.T) {
	mockRepo := new(MockUserRepo)
	mockJWT := new(MockJWTService)

	usecase := NewUserUsecase(mockRepo, mockJWT)

	req := &domain.UserLoginRequest{
		Email:    "test@example.com",
		Password: "wrongpassword",
	}

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("correctpassword"), bcrypt.DefaultCost)
	dbUser := &domain.User{
		ID:        uuid.New(),
		Email:     req.Email,
		Password:  string(hashedPassword),
		CreatedAt: time.Now(),
	}

	mockRepo.On("FindByEmail", mock.Anything, req.Email).Return(dbUser, nil)

	resp, err := usecase.Login(context.Background(), req)

	assert.Error(t, err)
	assert.Nil(t, resp)

	appErr, ok := domain.IsAppError(err)
	assert.True(t, ok)
	assert.Equal(t, domain.ErrUnauthorized, appErr.Type)

	mockRepo.AssertExpectations(t)
}
