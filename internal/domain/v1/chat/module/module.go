package module

import (
	"github.com/AsanovYusup/ai-agent/internal/domain/v1"
	"gorm.io/gorm"
	"log"
)

type ChatModule struct{}

func (m *ChatModule) AutoMigrate(db *gorm.DB) {
	err := db.AutoMigrate(&v1.Chat{})
	if err != nil {
		log.Fatal("auto migrate err: ", err)
		return
	}
}
