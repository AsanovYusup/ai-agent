package module

import (
	"github.com/AsanovYusup/ai-agent/internal/domain/v1"
	"gorm.io/gorm"
)

type MessageModule struct{}

func (m *MessageModule) AutoMigrate(db *gorm.DB) {
	err := db.AutoMigrate(&v1.Message{})
	if err != nil {
		return
	}
}
