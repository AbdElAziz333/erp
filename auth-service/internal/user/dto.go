package user

type UserDto struct {
	ID       uint64
	FullName string
}

type LoginResponse struct {
	User         UserDto
	AccessToken  string
	RefreshToken string
}

type CurrentUser struct {
	ID       uint64
	FullName string
	Role     string
	IsActive bool
}
