package service

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"

	"github.com/prateekbidve/go-backend/internal/config"
	"github.com/prateekbidve/go-backend/internal/dto"
	"github.com/prateekbidve/go-backend/internal/models"
	"github.com/prateekbidve/go-backend/pkg/utils"
)

type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) Create(ctx context.Context, user *models.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockUserRepository) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockUserRepository) Update(ctx context.Context, user *models.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepository) Delete(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockUserRepository) List(ctx context.Context, offset, limit int) ([]models.User, int64, error) {
	args := m.Called(ctx, offset, limit)
	return args.Get(0).([]models.User), args.Get(1).(int64), args.Error(2)
}

func testJWTConfig() config.JWTConfig {
	return config.JWTConfig{
		AccessSecret:        "test-access-secret-key",
		RefreshSecret:       "test-refresh-secret-key",
		AccessExpiryMinutes: 15,
		RefreshExpiryDays:   7,
	}
}

func testLogger() *zap.Logger {
	return zap.NewNop()
}

func newTestRedis() *redis.Client {
	return redis.NewClient(&redis.Options{Addr: "localhost:6379"})
}

func TestRegister_Success(t *testing.T) {
	mockRepo := new(MockUserRepository)
	redisClient := newTestRedis()
	defer redisClient.Close()

	svc := NewAuthService(mockRepo, redisClient, testJWTConfig(), testLogger())

	ctx := context.Background()
	req := dto.RegisterRequest{Email: "test@example.com", Password: "securepassword123"}

	mockRepo.On("GetByEmail", ctx, req.Email).Return(nil, nil)
	mockRepo.On("Create", ctx, mock.AnythingOfType("*models.User")).Return(nil)

	resp, err := svc.Register(ctx, req)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, req.Email, resp.User.Email)
	assert.Equal(t, "user", resp.User.Role)
	assert.NotEmpty(t, resp.AccessToken)
	assert.NotEmpty(t, resp.RefreshToken)
	mockRepo.AssertExpectations(t)
}

func TestRegister_UserAlreadyExists(t *testing.T) {
	mockRepo := new(MockUserRepository)
	redisClient := newTestRedis()
	defer redisClient.Close()

	svc := NewAuthService(mockRepo, redisClient, testJWTConfig(), testLogger())

	ctx := context.Background()
	req := dto.RegisterRequest{Email: "existing@example.com", Password: "password123"}

	existingUser := &models.User{ID: uuid.New(), Email: req.Email, Role: models.RoleUser}
	mockRepo.On("GetByEmail", ctx, req.Email).Return(existingUser, nil)

	resp, err := svc.Register(ctx, req)

	assert.ErrorIs(t, err, ErrUserAlreadyExists)
	assert.Nil(t, resp)
	mockRepo.AssertExpectations(t)
}

func TestLogin_Success(t *testing.T) {
	mockRepo := new(MockUserRepository)
	redisClient := newTestRedis()
	defer redisClient.Close()

	svc := NewAuthService(mockRepo, redisClient, testJWTConfig(), testLogger())

	ctx := context.Background()
	password := "securepassword123"
	hashedPassword, _ := utils.HashPassword(password)

	user := &models.User{
		ID:           uuid.New(),
		Email:        "test@example.com",
		PasswordHash: hashedPassword,
		Role:         models.RoleUser,
	}

	req := dto.LoginRequest{Email: user.Email, Password: password}
	mockRepo.On("GetByEmail", ctx, req.Email).Return(user, nil)

	resp, err := svc.Login(ctx, req)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, user.Email, resp.User.Email)
	assert.NotEmpty(t, resp.AccessToken)
	assert.NotEmpty(t, resp.RefreshToken)
	mockRepo.AssertExpectations(t)
}

func TestLogin_InvalidCredentials_WrongPassword(t *testing.T) {
	mockRepo := new(MockUserRepository)
	redisClient := newTestRedis()
	defer redisClient.Close()

	svc := NewAuthService(mockRepo, redisClient, testJWTConfig(), testLogger())

	ctx := context.Background()
	hashedPassword, _ := utils.HashPassword("correctpassword")

	user := &models.User{
		ID:           uuid.New(),
		Email:        "test@example.com",
		PasswordHash: hashedPassword,
		Role:         models.RoleUser,
	}

	req := dto.LoginRequest{Email: user.Email, Password: "wrongpassword"}
	mockRepo.On("GetByEmail", ctx, req.Email).Return(user, nil)

	resp, err := svc.Login(ctx, req)

	assert.ErrorIs(t, err, ErrInvalidCredentials)
	assert.Nil(t, resp)
	mockRepo.AssertExpectations(t)
}

func TestLogin_InvalidCredentials_UserNotFound(t *testing.T) {
	mockRepo := new(MockUserRepository)
	redisClient := newTestRedis()
	defer redisClient.Close()

	svc := NewAuthService(mockRepo, redisClient, testJWTConfig(), testLogger())

	ctx := context.Background()
	req := dto.LoginRequest{Email: "nonexistent@example.com", Password: "password123"}

	mockRepo.On("GetByEmail", ctx, req.Email).Return(nil, nil)

	resp, err := svc.Login(ctx, req)

	assert.ErrorIs(t, err, ErrInvalidCredentials)
	assert.Nil(t, resp)
	mockRepo.AssertExpectations(t)
}

func TestGetUserByID_Success(t *testing.T) {
	mockRepo := new(MockUserRepository)
	redisClient := newTestRedis()
	defer redisClient.Close()

	svc := NewAuthService(mockRepo, redisClient, testJWTConfig(), testLogger())

	ctx := context.Background()
	userID := uuid.New()
	user := &models.User{ID: userID, Email: "test@example.com", Role: models.RoleUser}

	mockRepo.On("GetByID", ctx, userID).Return(user, nil)

	resp, err := svc.GetUserByID(ctx, userID)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, user.Email, resp.Email)
	assert.Equal(t, userID, resp.ID)
	mockRepo.AssertExpectations(t)
}

func TestGetUserByID_NotFound(t *testing.T) {
	mockRepo := new(MockUserRepository)
	redisClient := newTestRedis()
	defer redisClient.Close()

	svc := NewAuthService(mockRepo, redisClient, testJWTConfig(), testLogger())

	ctx := context.Background()
	userID := uuid.New()

	mockRepo.On("GetByID", ctx, userID).Return(nil, nil)

	resp, err := svc.GetUserByID(ctx, userID)

	assert.ErrorIs(t, err, ErrUserNotFound)
	assert.Nil(t, resp)
	mockRepo.AssertExpectations(t)
}

func TestValidateAccessToken(t *testing.T) {
	cfg := testJWTConfig()
	user := &models.User{ID: uuid.New(), Email: "test@example.com", Role: models.RoleAdmin}

	mockRepo := new(MockUserRepository)
	redisClient := newTestRedis()
	defer redisClient.Close()

	svc := NewAuthService(mockRepo, redisClient, cfg, testLogger()).(*authService)

	token, err := svc.generateAccessToken(user)
	assert.NoError(t, err)
	assert.NotEmpty(t, token)

	claims, err := ValidateAccessToken(token, cfg.AccessSecret)
	assert.NoError(t, err)
	assert.Equal(t, user.ID, claims.UserID)
	assert.Equal(t, user.Email, claims.Email)
	assert.Equal(t, models.RoleAdmin, claims.Role)
}

func TestValidateAccessToken_Expired(t *testing.T) {
	cfg := testJWTConfig()
	cfg.AccessExpiryMinutes = 0

	user := &models.User{ID: uuid.New(), Email: "test@example.com", Role: models.RoleUser}

	mockRepo := new(MockUserRepository)
	redisClient := newTestRedis()
	defer redisClient.Close()

	svc := NewAuthService(mockRepo, redisClient, cfg, testLogger()).(*authService)

	token, err := svc.generateAccessToken(user)
	assert.NoError(t, err)

	time.Sleep(10 * time.Millisecond)

	_, err = ValidateAccessToken(token, cfg.AccessSecret)
	assert.Error(t, err)
}

func TestValidateAccessToken_WrongSecret(t *testing.T) {
	cfg := testJWTConfig()
	user := &models.User{ID: uuid.New(), Email: "test@example.com", Role: models.RoleUser}

	mockRepo := new(MockUserRepository)
	redisClient := newTestRedis()
	defer redisClient.Close()

	svc := NewAuthService(mockRepo, redisClient, cfg, testLogger()).(*authService)

	token, err := svc.generateAccessToken(user)
	assert.NoError(t, err)

	_, err = ValidateAccessToken(token, "wrong-secret")
	assert.Error(t, err)
}
