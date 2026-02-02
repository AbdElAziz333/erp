package user

import (
	"context"
	"errors"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

var mapper = NewMapper()

type Service interface {
	GetAll(ctx context.Context) ([]User, error)
	GetById(ctx context.Context, id uint64) (*UserDto, error)
	Create(ctx context.Context, r *CreateRequest) error
	Update(ctx context.Context, id uint64, user *UpdateRequest) error
	Delete(ctx context.Context, id uint64) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) GetAll(ctx context.Context) ([]User, error) {
	return s.repo.FindAll(ctx)
}

func (s *service) GetById(ctx context.Context, id uint64) (*UserDto, error) {
	user, _ := s.repo.FindById(ctx, id)
	mapped := mapper.userToDto(user)
	return mapped, nil
}

func (s *service) Create(ctx context.Context, r *CreateRequest) error {
	err := s.validData(r)

	if err != nil {
		return err
	}

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(r.Password), 12)

	user := User{
		FirstName: r.FirstName,
		LastName: r.LastName,
		Email: r.Email,
		Password: string(hashedPassword),
		PhoneNumber: r.PhoneNumber,
	}

	return s.repo.Create(ctx, &user)
}

func (s *service) Update(ctx context.Context, id uint64, r *UpdateRequest) error {
	existing, err := s.repo.FindById(ctx, id)

	if err != nil {
		return err
	}

	existing.FirstName = r.FirstName
	existing.LastName = r.LastName
	existing.Password = r.Password
	existing.PhoneNumber = r.PhoneNumber
	existing.Role = r.Role

	return s.repo.Update(ctx, existing)
}

func (s *service) Delete(ctx context.Context, id uint64) error {
	return s.repo.DeleteById(ctx, id)
}

func (s *service) validData(r *CreateRequest) error {
		if r.FirstName == "" || len(r.FirstName) < 3 {
		return errors.New("err: firstname must be longer than 3 characters.")
	}

	if r.LastName == "" || len(r.LastName) < 3 {
		return errors.New("err: lastname must be longer than 3 characters.")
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