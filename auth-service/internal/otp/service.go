package otp

import (
	"crypto/rand"
	"math/big"
)

const length = 6
const charset = "0123456789"

const verificationIdLength = 16
const verificationIdCharset = "abcdefghijklmnopqrstuvwxyz0123456789"

type Service struct {

}

func NewService() *Service {
	return &Service{}
}

func (s *Service) VerifyOtp() {

}

func (s *Service) GenerateOTP() (string, error) {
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

func (s *Service) GenerateVerificationId() (string, error) {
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