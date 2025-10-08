package module

import (
	"github.com/AsanovYusup/ai-agent/internal/domain/v1"
	"gorm.io/gorm"
)

type AgentModule struct{}

func (m *AgentModule) AutoMigrate(db *gorm.DB) {
	err := db.AutoMigrate(&v1.Agent{})
	if err != nil {
		return
	}
}
