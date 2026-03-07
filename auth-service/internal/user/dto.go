package user

type UserDto struct {
	ID       uint64
	FullName string
}

type CurrentUser struct {
	ID       uint64
	FullName string
	Role     string
	IsActive bool
}
