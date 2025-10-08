package module

import (
	"github.com/AsanovYusup/ai-agent/internal/domain/v1"
	"gorm.io/gorm"
)

type OrganizationModule struct{}

func (m *OrganizationModule) AutoMigrate(db *gorm.DB) {
	err := db.AutoMigrate(&v1.Organization{})
	if err != nil {
		return
	}
}
