package auth

import (
	"auth-service/internal/broker"
	"auth-service/internal/otp"
	"auth-service/internal/security"
	"auth-service/internal/user"
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
	"github.com/segmentio/kafka-go"

)

type Service interface {
	Signup(ctx context.Context, r *SignupRequest) (uint64, error)
	VerifyOTP(ctx context.Context, r *VerifyOTPRequest) (error)
	Login(ctx context.Context, r *LoginRequest) (LoginResponse, error)
	Logout(ctx context.Context) error
	RefreshToken(ctx context.Context, token string) (LoginResponse, error)
}

type service struct {
	repo       user.Repository
	jwtService *security.JWTService
	otpService *otp.Service
	redisClient *redis.Client
	kafkaClient *kafka.Client
}

func NewService(repo user.Repository, jwtService *security.JWTService, otpService *otp.Service, redisClient *redis.Client) Service {
	return &service{
		repo:       repo,
		jwtService: jwtService,
		otpService: otpService,
		redisClient: redisClient,
	}
}

func (s *service) Signup(ctx context.Context, r *SignupRequest) (uint64, error) {
	if s.repo.ExistsByEmail(ctx, r.Email) {
		return 0, errors.New("user already exists")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(r.Password), 12)
	if err != nil {
		return 0, err
	}

	user := NewMapper().SignUpRequestToUser(*r, string(hashedPassword))
	user.IsActive = false
	user.EmailVerified = false

	userIdStr := string(user.ID)

	result, err := s.repo.Create(ctx, user)
	if err != nil {
		return 0, err
	}

	otp, err := s.otpService.GenerateOTP()
	if err != nil {
		return 0, err
	}
	//TODO: we could hash otp before storing it and compare hashes..
	// verificationId := s.otpService.GenerateVerificationId()

	//send event to kafka
	kafka.NewProducer()

	s.redisClient.Set(ctx, "otp:user:" + userIdStr, otp, time.Duration(time.Minute * 10))

	return user.ID, nil
}

func (s *service) VerifyOTP(ctx context.Context, r *VerifyOTPRequest) error {
	userIdStr := string(r.UserID)

	otp := s.redisClient.Get(ctx, "otp:" + userIdStr)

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
	s.redisClient.Del(ctx, "otp:" + userIdStr)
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
