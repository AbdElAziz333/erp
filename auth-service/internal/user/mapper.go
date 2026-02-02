package user

type Mapper struct {}

func NewMapper() *Mapper {
	return &Mapper{}
}

func (m *Mapper) userToDto(user *User) *UserDto {
	return &UserDto{
		ID: user.ID,
		FirstName: user.FirstName,
		LastName: user.LastName,
	}
}

func (m *Mapper) CreateRequestToUser(request CreateRequest, user *User) *User {
	return &User{
		FirstName: request.FirstName,
		LastName: request.LastName,
		Email: request.Email,
		Password: request.Password,
		PhoneNumber: request.PhoneNumber,
	}
}