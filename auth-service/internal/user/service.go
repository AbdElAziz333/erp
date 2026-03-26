package user

import (
	"auth-service/internal/security"
	"context"
	"crypto/rand"
	"erp/pkg/kafka"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
)

const length = 6
const charset = "0123456789"

const verificationIdLength = 16
const verificationIdCharset = "abcdefghijklmnopqrstuvwxyz0123456789"

type Service interface {
	Signup(ctx context.Context, r *SignupRequest) (uuid.UUID, error)
	VerifyOTP(ctx context.Context, r *VerifyOTPRequest) (error)
	Login(ctx context.Context, r *LoginRequest) (LoginResponse, error)
	Logout(ctx context.Context) error
	RefreshToken(ctx context.Context, token string) (LoginResponse, error)

	GetCurrentUser(ctx context.Context, id uuid.UUID) (*CurrentUser, error)
	GetAll(ctx context.Context) ([]User, error)
	GetById(ctx context.Context, id uuid.UUID) (*UserDto, error)
	UpdateProperties(ctx context.Context, id uuid.UUID, r *UpdatePropertiesRequest) error
	UpdatePassword(ctx context.Context, id uuid.UUID, r *UpdatePasswordRequest) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type service struct {
	repo       Repository
	jwtService *security.JWTService
	redisClient *redis.Client
	kafkaProducer  *kafka.Producer
}

func NewService(repo Repository, jwtService *security.JWTService, redisClient *redis.Client, kafkaProducer *kafka.Producer) Service {
	return &service{
		repo:       repo,
		jwtService: jwtService,
		redisClient: redisClient,
		kafkaProducer: kafkaProducer,
	}
}

func (s *service) Signup(ctx context.Context, r *SignupRequest) (uuid.UUID, error) {
	if s.repo.ExistsByEmail(ctx, r.Email) {
		return uuid.Nil, errors.New("user already exists")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(r.Password), 12)
	if err != nil {
		return uuid.Nil, err
	}

	user := SignUpRequestToUser(*r, string(hashedPassword))
	user.IsActive = false
	user.EmailVerified = false

	result, err := s.repo.Create(ctx, user)
	if result.Error != nil {
		return uuid.Nil, result.Error
	}

	otp, err := GenerateOTP()
	if err != nil {
		return uuid.Nil, err
	}

	event := kafka.UserSignedupEvent{
		OTP: otp,
		Email: user.Email,
		Type: "user_signed_up",
	}

	s.kafkaProducer.Send(context.Background(), kafka.TopicAuthEvents, user.ID.String(), event)
	//TODO: we could hash otp before storing it and compare hashes..
	// verificationId := s.otpService.GenerateVerificationId()

	s.redisClient.Set(ctx, "otp:user:" + user.ID.String(), otp, time.Duration(time.Minute * 10))

	return user.ID, nil
}

func (s *service) VerifyOTP(ctx context.Context, r *VerifyOTPRequest) error {
	otp := s.redisClient.Get(ctx, "otp:" + r.UserID.String())

	if otp == nil {
		return fmt.Errorf("expired OTP")
	}

	if otp.Val() != r.OTP {
		return fmt.Errorf("invalid OTP")
	}

	user, err := s.repo.FindById(ctx, r.UserID)
	if err != nil {
		return err
	}

	user.IsActive = true
	user.EmailVerified = true

	event := kafka.VerifiedOTPEvent{
		Email: user.Email,
		Fullname: user.FullName,
		Type: "otp_verified",
	}

	s.kafkaProducer.Send(ctx, kafka.TopicAuthEvents, user.ID.String(), event)
	s.redisClient.Del(ctx, "otp:" + r.UserID.String())
	return nil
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


func (s *service) GetCurrentUser(ctx context.Context, id uuid.UUID) (*CurrentUser, error) {
	user, err := s.repo.FindById(ctx, id)
	if err != nil {
		return &CurrentUser{}, err
	}

	return UserToCurrent(user), nil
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

func (s *service) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeleteById(ctx, id)
}

func GenerateOTP() (string, error) {
	otp := make([]byte, length)

	for i := range otp {
		num, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		if err != nil {
			return "", err
		}

		otp[i] = charset[num.Int64()]
	}

	return string(otp), nil
}

func GenerateVerificationId() (string, error) {
	verificationId := make([]byte, verificationIdLength)

	for i := range verificationId {
		num, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		if err != nil {
			return "", err
		}

		verificationId[i] = charset[num.Int64()]
	}

	return string(verificationId), nil
}