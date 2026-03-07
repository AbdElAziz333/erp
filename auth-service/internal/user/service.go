package user

import (
	"auth-service/internal/security"
	"context"

	"golang.org/x/crypto/bcrypt"
)

var mapper = NewMapper()

type Service interface {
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

	s.repo.Update(ctx, user)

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

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(r.NewPassword), 12)
	if err != nil {
		return err
	}

	user.PasswordHash = string(hashedPassword)
	s.repo.Update(ctx, user)
	return nil
}

func (s *service) Delete(ctx context.Context, id uint64) error {
	return s.repo.DeleteById(ctx, id)
}
