package auth

type UserDto struct {
	ID       uint64
	FullName string
}

type LoginResponse struct {
	User         UserDto
	AccessToken  string
	RefreshToken string
}
