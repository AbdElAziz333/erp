package user

type UpdatePropertiesRequest struct {
	FullName string
	Role     string
}

type UpdatePasswordRequest struct {
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
}
