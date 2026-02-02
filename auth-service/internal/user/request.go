package user

type CreateRequest struct {
	FirstName string
	LastName string
	Email string
	Password string
	PhoneNumber string
	Role string
}

type UpdateRequest struct {
	FirstName string
	LastName string
	Password string
	PhoneNumber string
	Role string
}

type PasswordUpdateRequest struct {
	Password string
}