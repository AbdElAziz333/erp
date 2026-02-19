package user

import (
	"auth-service/internal/security"
	"context"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

var mapper = NewMapper()

type Service interface {
	Signup(ctx context.Context, r *SignupRequest) (UserDto, error)
	Login(ctx context.Context, r *LoginRequest) (LoginResponse, error)
	Logout(ctx context.Context) error
	RefreshToken(ctx context.Context, token string) (LoginResponse, error)
	GetCurrentUser(ctx context.Context, id uint64) (*CurrentUser, error)
	GetAll(ctx context.Context) ([]User, error)
	GetById(ctx context.Context, id uint64) (*UserDto, error)
	UpdateProperties(ctx context.Context, id uint64, r *UpdatePropertiesRequest) error
	UpdatePassword(ctx context.Context, id uint64, r *UpdatePasswordRequest) error
	Delete(ctx context.Context, id uint64) error
}

type service struct {
	repo       Repository
	jwtService *security.JWTService
}

func NewService(repo Repository, jwtService *security.JWTService) Service {
	return &service{
		repo:       repo,
		jwtService: jwtService,
	}
}

func (s *service) Signup(ctx context.Context, r *SignupRequest) (UserDto, error) {
	if s.repo.ExistsByEmail(ctx, r.Email) {
		return UserDto{}, errors.New("user already exists")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(r.Password), 12)

	if err != nil {
		return UserDto{}, err
	}

	user := NewMapper().SignUpRequestToUser(*r, string(hashedPassword))
	result, err := s.repo.Create(ctx, user)

	return UserDto{
		ID:       uint64(result.RowsAffected),
		FullName: r.FullName,
	}, nil
}

func (s *service) Login(ctx context.Context, r *LoginRequest) (LoginResponse, error) {
	user, err := s.repo.FindByEmail(ctx, r.Email)
	if err != nil {
		return LoginResponse{}, fmt.Errorf("user not found")
	}

	if err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(r.Password)); err != nil {
		return LoginResponse{}, fmt.Errorf("invalid password")
	}

	accessToken, err := s.jwtService.GenerateAccessToken(security.AccessTokenInput{UserID: user.ID, Role: user.Role})
	if err != nil {
		return LoginResponse{}, fmt.Errorf("failed to create access token")
	}

	refreshToken, err := s.jwtService.GenerateRefreshToken(user.ID)
	if err != nil {
		return LoginResponse{}, fmt.Errorf("failed to create refresh token")
	}

	return LoginResponse{
		User: UserDto{
			ID:       user.ID,
			FullName: user.FullName,
		},
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (s *service) Logout(ctx context.Context) error {
	// In a stateless JWT implementation, logout is usually handled by client-side token deletion.
	// For added security, one could implement a token blacklist here.
	return nil
}

func (s *service) RefreshToken(ctx context.Context, token string) (LoginResponse, error) {
	claims, err := s.jwtService.ValidateRefreshToken(token)
	if err != nil {
		return LoginResponse{}, fmt.Errorf("invalid refresh token: %w", err)
	}

	user, err := s.repo.FindById(ctx, claims.UserID)
	if err != nil {
		return LoginResponse{}, fmt.Errorf("user not found")
	}

	accessToken, err := s.jwtService.GenerateAccessToken(security.AccessTokenInput{
		UserID: user.ID,
		Role:   user.Role,
	})
	if err != nil {
		return LoginResponse{}, fmt.Errorf("failed to generate access token")
	}

	refreshToken, err := s.jwtService.GenerateRefreshToken(user.ID)
	if err != nil {
		return LoginResponse{}, fmt.Errorf("failed to generate refresh token")
	}

	return LoginResponse{
		User: UserDto{
			ID:       user.ID,
			FullName: user.FullName,
		},
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (s *service) GetCurrentUser(ctx context.Context, id uint64) (*CurrentUser, error) {
	user, err := s.repo.FindById(ctx, id)
	if err != nil {
		return &CurrentUser{}, err
	}

	return mapper.userToCurrent(user), nil
}

func (s *service) GetAll(ctx context.Context) ([]User, error) {
	return s.repo.FindAll(ctx)
}

func (s *service) GetById(ctx context.Context, id uint64) (*UserDto, error) {
	user, err := s.repo.FindById(ctx, id)

	if err != nil {
		return nil, err
	}

	return mapper.userToDto(user), nil
}

func (s *service) UpdateProperties(ctx context.Context, id uint64, r *UpdatePropertiesRequest) error {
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

	return nil
}

func (s *service) UpdatePassword(ctx context.Context, id uint64, r *UpdatePasswordRequest) error {
	user, err := s.repo.FindById(ctx, id)
	if err != nil {
		return err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(r.OldPassword)); err != nil {
		return err
	}

	user.PasswordHash = r.NewPassword
	return nil
}

func (s *service) Delete(ctx context.Context, id uint64) error {
	return s.repo.DeleteById(ctx, id)
}

func (s *service) validData(r *SignupRequest) error {
	if r.FullName == "" || len(r.FullName) < 3 {
		return errors.New("err: firstname must be longer than 3 characters.")
	}

	if r.Email == "" || !strings.Contains(r.Email, "@") {
		return errors.New("err: email must be valid.")
	}

	if r.Password == "" || len(r.Password) < 8 {
		return errors.New("err: password must be longer than 8 characters.")
	}

	if len(r.Password) > 72 {
		return errors.New("err: password must be less than 72 characters.")
	}

	return nil
}
