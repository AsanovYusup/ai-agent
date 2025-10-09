package dto

type CreateAgentDTO struct {
	UserID       uint   `json:"userId" binding:"required" validate:"min=2,max=256"`
	Name         string `json:"name" binding:"required" validate:"min=2,max=256"`
	SystemPrompt string `json:"system_prompt" binding:"required" validate:"max=5000"`
	Provider     string `json:"provider" validate:"omitempty,min=1,max=256"`
	Model        string `json:"model" binding:"required" validate:"min=1"`
}
