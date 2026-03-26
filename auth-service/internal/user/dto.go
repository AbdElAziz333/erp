package user

import "github.com/google/uuid"

type UserDto struct {
	ID       uuid.UUID
	FullName string
}

type CurrentUser struct {
	ID       uuid.UUID
	FullName string
	Role     string
	IsActive bool
}

type LoginResponse struct {
	User         UserDto
	AccessToken  string
	RefreshToken string
}

type SignupRequest struct {
	FullName string `json:"full_name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

type VerifyOTPRequest struct {
	VerificationID string
	OTP string
	UserID uuid.UUID
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type UpdatePropertiesRequest struct {
	FullName string
	Role     string
}

type UpdatePasswordRequest struct {
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
}

func UserToDto(user *User) *UserDto {
	return &UserDto{
		ID:       user.ID,
		FullName: user.FullName,
	}
}

func UserToCurrent(user *User) *CurrentUser {
	return &CurrentUser{
		ID:       user.ID,
		FullName: user.FullName,
		Role:     user.Role,
		IsActive: user.IsActive,
	}
}

func SignUpRequestToUser(r SignupRequest, hashedPassword string) *User {
	return &User{
		FullName:     r.FullName,
		Email:        r.Email,
		PasswordHash: hashedPassword,
	}
}
