package v1

import (
	"time"
)

type Agent struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	UserID       uint      `json:"user_id"` // agent owner
	User         User      `gorm:"foreignKey:UserID" json:"user"`
	Name         string    `json:"name"`
	SystemPrompt string    `json:"system_prompt"`
	Provider     string    `json:"provider"`
	Model        string    `json:"model"`
	CreatedAt    time.Time `json:"created_at"`
}

type Chat struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	AgentID   uint      `json:"agentId"`
	Agent     Agent     `gorm:"foreignKey:AgentID" json:"agent"`
	CreatedAt time.Time `json:"createdAt"`
	Messages  []Message `gorm:"foreignKey:ChatID" json:"messages,omitempty"`
}

type Message struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	ChatID    uint      `json:"chatId"`
	Content   string    `json:"content"`
	Sender    string    `json:"sender"` // "user" or "agent"
	Timestamp time.Time `json:"timestamp"`
}

type Organization struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `json:"name"`
	CreatorID uint      `json:"creatorId"`
	Creator   User      `gorm:"foreignKey:CreatorID" json:"creator"`
	CreatedAt time.Time `json:"createdAt"`
	Users     []User    `gorm:"many2many:organization_users;" json:"users,omitempty"`
}

type OrganizationUser struct {
	OrganizationID uint   `gorm:"primaryKey" json:"organizationId"`
	UserID         uint   `gorm:"primaryKey" json:"userId"`
	Role           string `json:"role"`
}

type User struct {
	ID            uint           `gorm:"primaryKey" json:"id"`
	Name          string         `json:"name"`
	Email         string         `gorm:"unique" json:"email"`
	Password      string         `json:"-"`
	CreatedAt     time.Time      `gorm:"autoCreateTime" json:"createdAt"`
	Organizations []Organization `gorm:"many2many:organization_users" json:"organizations,omitempty"`
}
