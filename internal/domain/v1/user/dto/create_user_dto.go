package dto

type CreateUserDTO struct {
	Name  string `json:"name" binding:"required" validate:"required,max=255"`
	Email string `json:"email" binding:"required" validate:"required,email"`
}
