package user

import (
	"auth-service/internal/security"
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
)

const verificationIdLength = 16
const verificationIdCharset = "abcdefghijklmnopqrstuvwxyz0123456789"

type Service interface {
	Login(ctx context.Context, r *LoginRequest) (LoginResponse, error)
	Logout(ctx context.Context) error
	UpdatePassword(ctx context.Context, id uuid.UUID, r *UpdatePasswordRequest) error
	ForgotPassword(ctx context.Context, r *ForgetPasswordRequest) error
	ResetPassword(ctx context.Context, r *ResetPasswordRequest) error

	GetAll(ctx context.Context) ([]User, error)
	GetById(ctx context.Context, id uuid.UUID) (*UserDto, error)
	GetCurrent(ctx context.Context, id uuid.UUID) (*CurrentUser, error)
	Create(ctx context.Context, r *CreateUserRequest) error
	UpdateProperties(ctx context.Context, id uuid.UUID, r *UpdatePropertiesRequest) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type TokenService interface {
	GenerateAccessToken(in security.AccessTokenInput) (string, error)
}

type EventProducer interface {
	Send(ctx context.Context, topic string, key string, event any) error
}

type service struct {
	repo          Repository
	jwtService    TokenService
	redisClient   *redis.Client
}

func NewService(repo Repository, jwtService TokenService, redisClient *redis.Client) Service {
	return &service{
		repo:          repo,
		jwtService:    jwtService,
		redisClient:   redisClient,
	}
}

func (s *service) Login(ctx context.Context, r *LoginRequest) (LoginResponse, error) {
	user, err := s.repo.FindByEmail(ctx, r.Email)
	if err != nil {
		return LoginResponse{}, fmt.Errorf("user not found %w", err)
	}

	if user.IsActive == false {
		return LoginResponse{}, errors.New("user is not active")
	}

	if user.EmailVerified == false {
		return LoginResponse{}, errors.New("user is not verified")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(r.Password)); err != nil {
		return LoginResponse{}, fmt.Errorf("invalid password %w", err)
	}

	accessToken, err := s.jwtService.GenerateAccessToken(security.AccessTokenInput{UserID: user.ID, Role: user.Role})
	if err != nil {
		return LoginResponse{}, fmt.Errorf("failed to create access token %w", err)
	}

	return LoginResponse{
		User: UserDto{
			ID:       user.ID,
			FullName: user.FullName,
		},
		AccessToken:  accessToken,
	}, nil
}

func (s *service) Logout(ctx context.Context) error {
	// In a stateless JWT implementation, logout is usually handled by client-side token deletion.
	// For added security, one could implement a token blacklist here.
	return nil
}

func (s *service) UpdatePassword(ctx context.Context, id uuid.UUID, r *UpdatePasswordRequest) error {
	user, err := s.repo.FindById(ctx, id)
	if err != nil {
		return err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(r.OldPassword)); err != nil {
		return err
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(r.NewPassword), 12)
	if err != nil {
		return err
	}

	user.PasswordHash = string(hashedPassword)
	s.repo.Update(ctx, user)
	return nil
}

func (s *service) ForgotPassword(ctx context.Context, r *ForgetPasswordRequest) error {
	return nil
}

func (s *service) ResetPassword(ctx context.Context, r *ResetPasswordRequest) error {

	return nil
}

func (s *service) GetAll(ctx context.Context) ([]User, error) {
	return s.repo.FindAll(ctx)
}

func (s *service) GetById(ctx context.Context, id uuid.UUID) (*UserDto, error) {
	user, err := s.repo.FindById(ctx, id)

	if err != nil {
		return nil, err
	}

	return UserToDto(user), nil
}

func (s *service) GetCurrent(ctx context.Context, id uuid.UUID) (*CurrentUser, error) {
	user, err := s.repo.FindById(ctx, id)
	if err != nil {
		return &CurrentUser{}, err
	}

	return UserToCurrent(user), nil
}

func (s *service) Create(ctx context.Context, r *CreateUserRequest) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(r.Password), 12)
	if err != nil {
		return err
	}
	
	user := CreateRequestToUser(*r, string(hashedPassword))
	s.repo.Create(ctx, user)
	return nil
}

func (s *service) UpdateProperties(ctx context.Context, id uuid.UUID, r *UpdatePropertiesRequest) error {
	user, err := s.repo.FindById(ctx, id)
	if err != nil {
		return err
	}

	if r.FullName != "" {
		user.FullName = r.FullName
	}

	if r.Role != "" {
		user.Role = r.Role
	}

	s.repo.Update(ctx, user)

	return nil
}

func (s *service) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeleteById(ctx, id)
}

func (s *service) validData(r *CreateUserRequest) error {
	if r.FullName == "" || len(r.FullName) < 3 {
		return errors.New("firstname must be longer than 3 characters.")
	}

	if r.Email == "" || !strings.Contains(r.Email, "@") {
		return errors.New("email must be valid.")
	}

	if r.Password == "" || len(r.Password) < 8 {
		return errors.New("password must be longer than 8 characters.")
	}

	if len(r.Password) > 72 {
		return errors.New("password must be less than 72 characters.")
	}

	return nil
}