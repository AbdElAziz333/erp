package auth

type SignupRequest struct {
	FullName string `json:"full_name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

type VerifyOTPRequest struct {
	VerificationID string
	OTP string
	UserID uint64
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
