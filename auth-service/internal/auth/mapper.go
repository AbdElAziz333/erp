package auth

import "auth-service/internal/user"

type Mapper struct{}

func NewMapper() *Mapper {
	return &Mapper{}
}

func (m *Mapper) userToDto(user *user.User) *UserDto {
	return &UserDto{
		ID:       user.ID,
		FullName: user.FullName,
	}
}

func (m *Mapper) SignUpRequestToUser(r SignupRequest, hashedPassword string) *user.User {
	return &user.User{
		FullName:     r.FullName,
		Email:        r.Email,
		PasswordHash: hashedPassword,
	}
}
