package kafka

type UserSignedupEvent struct {
	OTP string `json:"otp"`
	Email string `json:"email"`
	Type string `json:"type"`
}

type VerifiedOTPEvent struct {
	Email string `json:"email"`
	Fullname string `json:"fullname"`
	Type string `json:"type"`
}