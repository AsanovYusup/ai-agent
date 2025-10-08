package module

import (
	"github.com/AsanovYusup/ai-agent/internal/domain/v1"
	"gorm.io/gorm"
)

type UserModule struct{}

func (m *UserModule) AutoMigrate(db *gorm.DB) {
	err := db.AutoMigrate(&v1.User{})
	if err != nil {
		return
	}
}
