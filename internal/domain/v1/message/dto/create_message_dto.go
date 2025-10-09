package dto

type CreateMessageDTO struct {
	ChatID  uint   `json:"chatId"`
	Content string `json:"content" binding:"required" validate:"min=1,max=1000"`
	Sender  string `json:"sender" binding:"required" validate:"oneof=agent user"`
}
