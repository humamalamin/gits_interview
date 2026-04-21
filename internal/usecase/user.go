package usecase

import (
	"context"

	"gits-interview/internal/domain"
	"gits-interview/internal/infrastructure"
	"gits-interview/pkg/logger"
	"golang.org/x/crypto/bcrypt"
	"go.uber.org/zap"
)

type userUsecase struct {
	userRepo   domain.UserRepository
	jwtService infrastructure.JWTService
}

func NewUserUsecase(repo domain.UserRepository, jwt infrastructure.JWTService) domain.UserUsecase {
	return &userUsecase{
		userRepo:   repo,
		jwtService: jwt,
	}
}

func (u *userUsecase) Register(ctx context.Context, req *domain.UserRegistrationRequest) (*domain.User, error) {
	// Check if user exists
	existingUser, _ := u.userRepo.FindByEmail(ctx, req.Email)
	if existingUser != nil {
		logger.Log.Warn("registration attempt with existing email", zap.String("email", req.Email))
		return nil, domain.NewAppError(domain.ErrConflict, "email already exists", nil)
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		logger.Log.Error("password hashing failed", zap.Error(err))
		return nil, domain.NewAppError(domain.ErrInternal, "failed to process password", err)
	}

	user := &domain.User{
		Email:    req.Email,
		Password: string(hashedPassword),
	}

	err = u.userRepo.Create(ctx, user)
	if err != nil {
		logger.Log.Error("failed to create user in db", zap.Error(err))
		return nil, domain.NewAppError(domain.ErrInternal, "failed to create user", err)
	}

	return user, nil
}

func (u *userUsecase) Login(ctx context.Context, req *domain.UserLoginRequest) (*domain.UserLoginResponse, error) {
	user, err := u.userRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrUnauthorized, "invalid email or password", nil)
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
	if err != nil {
		return nil, domain.NewAppError(domain.ErrUnauthorized, "invalid email or password", nil)
	}

	token, err := u.jwtService.GenerateToken(user)
	if err != nil {
		logger.Log.Error("failed to generate jwt token", zap.Error(err))
		return nil, domain.NewAppError(domain.ErrInternal, "failed to generate token", err)
	}

	return &domain.UserLoginResponse{
		Token: token,
		User:  user,
	}, nil
}
