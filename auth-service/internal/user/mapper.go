package user

type Mapper struct{}

func NewMapper() *Mapper {
	return &Mapper{}
}

func (m *Mapper) userToDto(user *User) *UserDto {
	return &UserDto{
		ID:       user.ID,
		FullName: user.FullName,
	}
}

func (m *Mapper) SignUpRequestToUser(r SignupRequest, hashedPassword string) *User {
	return &User{
		FullName:     r.FullName,
		Email:        r.Email,
		PasswordHash: hashedPassword,
	}
}

func (m *Mapper) userToCurrent(user *User) *CurrentUser {
	return &CurrentUser{
		ID:       user.ID,
		FullName: user.FullName,
		Role:     user.Role,
		IsActive: user.IsActive,
	}
}
