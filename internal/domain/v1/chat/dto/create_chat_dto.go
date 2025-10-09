package dto

type CreateChatDTO struct {
	AgentID uint `json:"agentId" binding:"required"`
}
